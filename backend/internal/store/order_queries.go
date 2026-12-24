package store

import (
	"context"
	"crypto/rand"
	"fmt"
	"sort"
	"strings"
	"time"

	"gearforge/backend/internal/checkout"
	"gearforge/backend/internal/orders"
	"gearforge/backend/internal/payments"
	"gearforge/backend/internal/platform"
	"gearforge/backend/internal/promotions"

	"github.com/jackc/pgx/v5"
)

type PlaceOrderInput struct {
	UserID          *int64
	Items           map[int64]int // variant_id -> quantity
	VoucherCode     string
	CustomerName    string
	CustomerPhone   string
	CustomerEmail   string
	ShippingAddress string
	Note            string
	PaymentMethod   string
	SimulateFailure bool
	IdempotencyKey  string
	CartID          int64 // cleared on success when >0
}

func orderCode() string {
	const alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	var sb strings.Builder
	sb.WriteString("GF")
	for _, c := range b {
		sb.WriteByte(alphabet[int(c)%len(alphabet)])
	}
	return sb.String()
}

// PlaceOrder is the checkout transaction: atomic stock reservation,
// flash quota, voucher use, snapshot prices, idempotency.
func (s *Store) PlaceOrder(ctx context.Context, in PlaceOrderInput) (Order, bool, error) {
	if in.IdempotencyKey == "" {
		return Order{}, false, platform.Err(400, "idempotency_key_required", "Thiếu header Idempotency-Key")
	}
	// Fast path first: same key returns the original order even if the
	// cart has since been cleared.
	if existing, err := s.orderByIdempotencyKey(ctx, in.IdempotencyKey); err == nil {
		return existing, true, nil
	}
	if len(in.Items) == 0 {
		return Order{}, false, platform.BadRequest("Giỏ hàng trống")
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Order{}, false, err
	}
	defer tx.Rollback(ctx)

	variantIDs := make([]int64, 0, len(in.Items))
	for id := range in.Items {
		variantIDs = append(variantIDs, id)
	}
	sort.Slice(variantIDs, func(i, j int) bool { return variantIDs[i] < variantIDs[j] })

	type line struct {
		variantID, productID                 int64
		productName, variantName, sku, image string
		price, salePrice                     int64
		qty, flashQty                        int
		flashItemID                          *int64
	}
	lines := []line{}
	var totals promotions.CartTotals
	var subtotal, flashDiscount int64
	now := time.Now()

	for _, vid := range variantIDs {
		qty := in.Items[vid]
		if qty <= 0 {
			return Order{}, false, platform.BadRequest("Số lượng không hợp lệ")
		}
		var l line
		var onHand, reserved int
		var isActive bool
		err := tx.QueryRow(ctx, `SELECT v.id, p.id, p.name, v.name, v.sku, p.image_url, v.price,
			v.stock_on_hand, v.stock_reserved, v.is_active AND p.is_active
			FROM product_variants v JOIN products p ON p.id=v.product_id
			WHERE v.id=$1 FOR UPDATE OF v`, vid).
			Scan(&l.variantID, &l.productID, &l.productName, &l.variantName, &l.sku, &l.image, &l.price, &onHand, &reserved, &isActive)
		if err == pgx.ErrNoRows {
			return Order{}, false, platform.NotFound("Không tìm thấy biến thể sản phẩm")
		}
		if err != nil {
			return Order{}, false, err
		}
		if !isActive {
			return Order{}, false, platform.Unprocessable("Sản phẩm " + l.productName + " đã ngừng bán")
		}
		if onHand-reserved < qty {
			return Order{}, false, platform.Err(422, "out_of_stock",
				fmt.Sprintf("Sản phẩm %s chỉ còn %d, không đủ số lượng đặt", l.productName, onHand-reserved))
		}
		l.qty = qty
		// Live flash sale for this variant (server time), locked for quota.
		var flashID int64
		var quota, sold int
		err = tx.QueryRow(ctx, `SELECT fsi.id, fsi.sale_price, fsi.quota, fsi.sold_count
			FROM flash_sale_items fsi JOIN flash_sales fs ON fs.id=fsi.flash_sale_id
			WHERE fsi.variant_id=$1 AND fs.is_active AND fs.starts_at<=now() AND fs.ends_at>now()
			ORDER BY fs.ends_at LIMIT 1 FOR UPDATE OF fsi`, vid).
			Scan(&flashID, &l.salePrice, &quota, &sold)
		if err != nil && err != pgx.ErrNoRows {
			return Order{}, false, err
		}
		if err == nil {
			l.flashQty = promotions.FlashQty(qty, quota-sold)
			if l.flashQty > 0 {
				l.flashItemID = &flashID
			}
		}
		lines = append(lines, l)
		subtotal += l.price * int64(qty)
		flashDiscount += (l.price - l.salePrice) * int64(l.flashQty)
		totals.FlashTotal += l.salePrice * int64(l.flashQty)
		totals.NonFlashTotal += l.price * int64(qty-l.flashQty)
	}
	totals.ShippingFee = checkout.ShippingFee(totals.MerchandiseTotal())

	// Voucher: explicit code, else auto-pick best (SPEC 4.3).
	var chosen *Voucher
	var voucherResult promotions.Result
	if strings.TrimSpace(in.VoucherCode) != "" {
		v, err := scanVoucher(tx.QueryRow(ctx, `SELECT `+voucherCols+` FROM vouchers WHERE upper(code)=upper($1) FOR UPDATE`, in.VoucherCode))
		if err == pgx.ErrNoRows {
			return Order{}, false, platform.Err(422, "voucher_invalid", "Mã giảm giá không tồn tại")
		}
		if err != nil {
			return Order{}, false, err
		}
		voucherResult = promotions.Evaluate(v.ToPromo(), totals, now)
		if !voucherResult.Valid {
			return Order{}, false, platform.Err(422, "voucher_invalid", voucherResult.Reason)
		}
		chosen = &v
	} else {
		rows, err := tx.Query(ctx, `SELECT `+voucherCols+` FROM vouchers WHERE is_active FOR UPDATE`)
		if err != nil {
			return Order{}, false, err
		}
		candidates := []Voucher{}
		promos := []promotions.Voucher{}
		for rows.Next() {
			v, err := scanVoucher(rows)
			if err != nil {
				rows.Close()
				return Order{}, false, err
			}
			candidates = append(candidates, v)
			promos = append(promos, v.ToPromo())
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return Order{}, false, err
		}
		if best, res, ok := promotions.BestVoucher(promos, totals, now); ok {
			for i := range candidates {
				if candidates[i].ID == best.ID {
					chosen = &candidates[i]
					voucherResult = res
					break
				}
			}
		}
	}

	method := payments.NormalizeMethod(in.PaymentMethod)
	paymentStatus, orderStatus := payments.Simulate(method, in.SimulateFailure)
	total := checkout.Total(totals.MerchandiseTotal(), voucherResult.Discount, totals.ShippingFee, voucherResult.ShippingDiscount)

	var voucherID *int64
	voucherCode := ""
	if chosen != nil {
		voucherID = &chosen.ID
		voucherCode = chosen.Code
		// Atomic voucher use.
		ct, err := tx.Exec(ctx, `UPDATE vouchers SET used_count=used_count+1, updated_at=now()
			WHERE id=$1 AND (usage_limit=0 OR used_count<usage_limit)`, chosen.ID)
		if err != nil {
			return Order{}, false, err
		}
		if ct.RowsAffected() == 0 {
			return Order{}, false, platform.Err(422, "voucher_invalid", "Mã giảm giá đã hết lượt sử dụng")
		}
	}

	// Atomic stock reservation + flash quota.
	for _, l := range lines {
		ct, err := tx.Exec(ctx, `UPDATE product_variants SET stock_reserved=stock_reserved+$2, updated_at=now()
			WHERE id=$1 AND stock_on_hand-stock_reserved>=$2`, l.variantID, l.qty)
		if err != nil {
			return Order{}, false, err
		}
		if ct.RowsAffected() == 0 {
			return Order{}, false, platform.Err(422, "out_of_stock", "Sản phẩm "+l.productName+" vừa hết hàng")
		}
		if l.flashQty > 0 && l.flashItemID != nil {
			ct, err := tx.Exec(ctx, `UPDATE flash_sale_items SET sold_count=sold_count+$2
				WHERE id=$1 AND sold_count+$2<=quota`, *l.flashItemID, l.flashQty)
			if err != nil {
				return Order{}, false, err
			}
			if ct.RowsAffected() == 0 {
				return Order{}, false, platform.Err(422, "flash_sale_sold_out", "Suất flash sale vừa hết, vui lòng thử lại")
			}
		}
	}

	code := orderCode()
	var orderID int64
	err = tx.QueryRow(ctx, `INSERT INTO orders(code,user_id,customer_name,customer_phone,customer_email,
		shipping_address,note,status,payment_method,payment_status,subtotal,flash_discount,
		voucher_id,voucher_code,voucher_discount,shipping_fee,shipping_discount,total,idempotency_key)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19) RETURNING id`,
		code, in.UserID, in.CustomerName, in.CustomerPhone, in.CustomerEmail, in.ShippingAddress, in.Note,
		orderStatus, method, paymentStatus, subtotal, flashDiscount, voucherID, voucherCode,
		voucherResult.Discount, totals.ShippingFee, voucherResult.ShippingDiscount, total, in.IdempotencyKey).Scan(&orderID)
	if err != nil {
		// Concurrent duplicate idempotency key: return the winner's order.
		_ = tx.Rollback(ctx)
		if strings.Contains(err.Error(), "idempotency") || strings.Contains(err.Error(), "duplicate") {
			if existing, e2 := s.orderByIdempotencyKey(ctx, in.IdempotencyKey); e2 == nil {
				return existing, true, nil
			}
		}
		return Order{}, false, err
	}

	for _, l := range lines {
		// Split flash / regular portions so cancel restores quota exactly.
		if l.flashQty > 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO order_items(order_id,variant_id,product_id,product_name,variant_name,sku,image_url,
				unit_price,effective_price,is_flash_sale,flash_sale_item_id,quantity,line_total)
				VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,TRUE,$10,$11,$12)`,
				orderID, l.variantID, l.productID, l.productName, l.variantName, l.sku, l.image,
				l.price, l.salePrice, l.flashItemID, l.flashQty, l.salePrice*int64(l.flashQty)); err != nil {
				return Order{}, false, err
			}
		}
		if rest := l.qty - l.flashQty; rest > 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO order_items(order_id,variant_id,product_id,product_name,variant_name,sku,image_url,
				unit_price,effective_price,is_flash_sale,quantity,line_total)
				VALUES($1,$2,$3,$4,$5,$6,$7,$8,$8,FALSE,$9,$10)`,
				orderID, l.variantID, l.productID, l.productName, l.variantName, l.sku, l.image,
				l.price, rest, l.price*int64(rest)); err != nil {
				return Order{}, false, err
			}
		}
		var onHand, reserved int
		_ = tx.QueryRow(ctx, `SELECT stock_on_hand, stock_reserved FROM product_variants WHERE id=$1`, l.variantID).Scan(&onHand, &reserved)
		if _, err := tx.Exec(ctx, `INSERT INTO inventory_logs(variant_id,actor_label,reason,delta_reserved,on_hand_after,reserved_after)
			VALUES($1,'checkout',$2,$3,$4,$5)`, l.variantID, "Giữ kho cho đơn "+code, l.qty, onHand, reserved); err != nil {
			return Order{}, false, err
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO order_timeline(order_id,status,actor,reason) VALUES($1,$2,'system',$3)`,
		orderID, orderStatus, "Đơn hàng được tạo"); err != nil {
		return Order{}, false, err
	}
	payStatus := paymentStatus
	if method == "cod" {
		payStatus = "pending"
	}
	if _, err := tx.Exec(ctx, `INSERT INTO payments(order_id,method,status,amount,transaction_code,is_simulated)
		VALUES($1,$2,$3,$4,$5,TRUE)`, orderID, method, payStatus, total, code+"-"+method); err != nil {
		return Order{}, false, err
	}
	if in.CartID > 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM cart_items WHERE cart_id=$1`, in.CartID); err != nil {
			return Order{}, false, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		if existing, e2 := s.orderByIdempotencyKey(ctx, in.IdempotencyKey); e2 == nil {
			return existing, true, nil
		}
		return Order{}, false, err
	}
	order, err := s.GetOrderByCode(ctx, code, false)
	return order, false, err
}

func (s *Store) orderByIdempotencyKey(ctx context.Context, key string) (Order, error) {
	var code string
	err := s.Pool.QueryRow(ctx, `SELECT code FROM orders WHERE idempotency_key=$1`, key).Scan(&code)
	if err != nil {
		return Order{}, err
	}
	return s.GetOrderByCode(ctx, code, false)
}

const orderCols = `id,code,user_id,customer_name,customer_phone,customer_email,shipping_address,note,
	status,payment_method,payment_status,subtotal,flash_discount,voucher_code,voucher_discount,
	shipping_fee,shipping_discount,total,created_at,updated_at`

func scanOrder(row pgx.Row) (Order, error) {
	var o Order
	err := row.Scan(&o.ID, &o.Code, &o.UserID, &o.CustomerName, &o.CustomerPhone, &o.CustomerEmail,
		&o.ShippingAddress, &o.Note, &o.Status, &o.PaymentMethod, &o.PaymentStatus, &o.Subtotal,
		&o.FlashDiscount, &o.VoucherCode, &o.VoucherDiscount, &o.ShippingFee, &o.ShippingDiscount,
		&o.Total, &o.CreatedAt, &o.UpdatedAt)
	o.PaymentNote = payments.SimulatedNote
	o.Items = []OrderItem{}
	o.Timeline = []TimelineEntry{}
	return o, err
}

func (s *Store) GetOrderByCode(ctx context.Context, code string, includeInternal bool) (Order, error) {
	o, err := scanOrder(s.Pool.QueryRow(ctx, `SELECT `+orderCols+` FROM orders WHERE code=$1`, code))
	if err == pgx.ErrNoRows {
		return o, platform.NotFound("Không tìm thấy đơn hàng")
	}
	if err != nil {
		return o, err
	}
	return s.attachOrderDetails(ctx, o, includeInternal)
}

func (s *Store) attachOrderDetails(ctx context.Context, o Order, includeInternal bool) (Order, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id,variant_id,product_id,product_name,variant_name,sku,image_url,
		unit_price,effective_price,is_flash_sale,quantity,line_total FROM order_items WHERE order_id=$1 ORDER BY id`, o.ID)
	if err != nil {
		return o, err
	}
	defer rows.Close()
	o.Items = []OrderItem{}
	for rows.Next() {
		var it OrderItem
		if err := rows.Scan(&it.ID, &it.VariantID, &it.ProductID, &it.ProductName, &it.VariantName, &it.SKU,
			&it.ImageURL, &it.UnitPrice, &it.EffectivePrice, &it.IsFlashSale, &it.Quantity, &it.LineTotal); err != nil {
			return o, err
		}
		o.Items = append(o.Items, it)
	}
	if err := rows.Err(); err != nil {
		return o, err
	}
	trows, err := s.Pool.Query(ctx, `SELECT status,actor,reason,is_internal,created_at FROM order_timeline
		WHERE order_id=$1 AND ($2 OR NOT is_internal) ORDER BY created_at, id`, o.ID, includeInternal)
	if err != nil {
		return o, err
	}
	defer trows.Close()
	o.Timeline = []TimelineEntry{}
	for trows.Next() {
		var t TimelineEntry
		if err := trows.Scan(&t.Status, &t.Actor, &t.Reason, &t.IsInternal, &t.CreatedAt); err != nil {
			return o, err
		}
		o.Timeline = append(o.Timeline, t)
	}
	return o, trows.Err()
}

func normalizePhone(p string) string {
	var b strings.Builder
	for _, r := range p {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	s := b.String()
	if strings.HasPrefix(s, "84") && len(s) > 9 {
		s = "0" + s[2:]
	}
	return s
}

// LookupOrder: code + phone; any mismatch is 404 (no enumeration).
func (s *Store) LookupOrder(ctx context.Context, code, phone string) (Order, error) {
	o, err := s.GetOrderByCode(ctx, strings.TrimSpace(code), false)
	if err != nil {
		return o, platform.NotFound("Không tìm thấy đơn hàng với mã và số điện thoại này")
	}
	if normalizePhone(o.CustomerPhone) != normalizePhone(phone) {
		return Order{}, platform.NotFound("Không tìm thấy đơn hàng với mã và số điện thoại này")
	}
	return o, nil
}

func (s *Store) ListUserOrders(ctx context.Context, userID int64, page, size int) ([]Order, int, error) {
	var total int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM orders WHERE user_id=$1`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.Pool.Query(ctx, `SELECT `+orderCols+` FROM orders WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	for i := range out {
		out[i], err = s.attachOrderDetails(ctx, out[i], false)
		if err != nil {
			return nil, 0, err
		}
	}
	return out, total, nil
}

// restoreOnCancel runs inside tx; caller holds the order row lock and has
// verified the order is not already cancelled, so restore happens once.
func restoreOnCancel(ctx context.Context, tx pgx.Tx, orderID int64, code string, voucherID *int64) error {
	rows, err := tx.Query(ctx, `SELECT variant_id, flash_sale_item_id, quantity, is_flash_sale FROM order_items WHERE order_id=$1`, orderID)
	if err != nil {
		return err
	}
	type item struct {
		variantID   *int64
		flashItemID *int64
		qty         int
		isFlash     bool
	}
	items := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.variantID, &it.flashItemID, &it.qty, &it.isFlash); err != nil {
			rows.Close()
			return err
		}
		items = append(items, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, it := range items {
		if it.variantID != nil {
			if _, err := tx.Exec(ctx, `UPDATE product_variants SET stock_reserved=GREATEST(stock_reserved-$2,0), updated_at=now() WHERE id=$1`,
				*it.variantID, it.qty); err != nil {
				return err
			}
			var onHand, reserved int
			_ = tx.QueryRow(ctx, `SELECT stock_on_hand,stock_reserved FROM product_variants WHERE id=$1`, *it.variantID).Scan(&onHand, &reserved)
			if _, err := tx.Exec(ctx, `INSERT INTO inventory_logs(variant_id,actor_label,reason,delta_reserved,on_hand_after,reserved_after)
				VALUES($1,'cancel',$2,$3,$4,$5)`, *it.variantID, "Hoàn kho hủy đơn "+code, -it.qty, onHand, reserved); err != nil {
				return err
			}
		}
		if it.isFlash && it.flashItemID != nil {
			if _, err := tx.Exec(ctx, `UPDATE flash_sale_items SET sold_count=GREATEST(sold_count-$2,0) WHERE id=$1`,
				*it.flashItemID, it.qty); err != nil {
				return err
			}
		}
	}
	if voucherID != nil {
		if _, err := tx.Exec(ctx, `UPDATE vouchers SET used_count=GREATEST(used_count-1,0), updated_at=now() WHERE id=$1`, *voucherID); err != nil {
			return err
		}
	}
	return nil
}

// CancelOrder is idempotent: cancelling an already-cancelled order returns
// it without restoring stock/voucher/quota a second time.
func (s *Store) CancelOrder(ctx context.Context, code, actor, reason string) (Order, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Order{}, err
	}
	defer tx.Rollback(ctx)
	var orderID int64
	var status, paymentStatus string
	var voucherID *int64
	err = tx.QueryRow(ctx, `SELECT id,status,payment_status,voucher_id FROM orders WHERE code=$1 FOR UPDATE`, code).
		Scan(&orderID, &status, &paymentStatus, &voucherID)
	if err == pgx.ErrNoRows {
		return Order{}, platform.NotFound("Không tìm thấy đơn hàng")
	}
	if err != nil {
		return Order{}, err
	}
	if status == orders.StatusCancelled {
		_ = tx.Rollback(ctx)
		return s.GetOrderByCode(ctx, code, false)
	}
	if !orders.CanCancel(status) {
		return Order{}, platform.Err(409, "invalid_transition", "Đơn ở trạng thái "+status+" không thể hủy")
	}
	if err := restoreOnCancel(ctx, tx, orderID, code, voucherID); err != nil {
		return Order{}, err
	}
	newPay := paymentStatus
	if paymentStatus == "paid" {
		newPay = "refunded"
	}
	if _, err := tx.Exec(ctx, `UPDATE orders SET status='cancelled', payment_status=$2, updated_at=now() WHERE id=$1`, orderID, newPay); err != nil {
		return Order{}, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO order_timeline(order_id,status,actor,reason) VALUES($1,'cancelled',$2,$3)`,
		orderID, actor, reason); err != nil {
		return Order{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Order{}, err
	}
	return s.GetOrderByCode(ctx, code, false)
}

// ChangeOrderStatus enforces the state machine and stock side effects.
func (s *Store) ChangeOrderStatus(ctx context.Context, code, to, actor, reason string, internal bool) (Order, error) {
	if !orders.ValidStatus(to) {
		return Order{}, platform.BadRequest("Trạng thái không hợp lệ: " + to)
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Order{}, err
	}
	defer tx.Rollback(ctx)
	var orderID int64
	var status, paymentStatus, method string
	var voucherID *int64
	err = tx.QueryRow(ctx, `SELECT id,status,payment_status,payment_method,voucher_id FROM orders WHERE code=$1 FOR UPDATE`, code).
		Scan(&orderID, &status, &paymentStatus, &method, &voucherID)
	if err == pgx.ErrNoRows {
		return Order{}, platform.NotFound("Không tìm thấy đơn hàng")
	}
	if err != nil {
		return Order{}, err
	}
	if !orders.CanTransition(status, to) {
		return Order{}, platform.Err(409, "invalid_transition",
			fmt.Sprintf("Không thể chuyển đơn từ %s sang %s", status, to))
	}
	switch to {
	case orders.StatusCancelled:
		if err := restoreOnCancel(ctx, tx, orderID, code, voucherID); err != nil {
			return Order{}, err
		}
		if paymentStatus == "paid" {
			paymentStatus = "refunded"
		}
	case orders.StatusDelivered:
		// Goods leave the warehouse: on_hand and reserved both drop.
		if _, err := tx.Exec(ctx, `UPDATE product_variants v SET
			stock_on_hand=GREATEST(v.stock_on_hand - agg.qty,0),
			stock_reserved=GREATEST(v.stock_reserved - agg.qty,0), updated_at=now()
			FROM (SELECT variant_id, sum(quantity) qty FROM order_items WHERE order_id=$1 AND variant_id IS NOT NULL GROUP BY variant_id) agg
			WHERE v.id=agg.variant_id`, orderID); err != nil {
			return Order{}, err
		}
		if method == "cod" {
			paymentStatus = "paid" // cash collected on delivery
		}
		if err := logOrderInventory(ctx, tx, orderID, code, actor, "Xuất kho giao đơn "+code, true); err != nil {
			return Order{}, err
		}
	case orders.StatusReturned:
		if _, err := tx.Exec(ctx, `UPDATE product_variants v SET
			stock_on_hand=v.stock_on_hand + agg.qty, updated_at=now()
			FROM (SELECT variant_id, sum(quantity) qty FROM order_items WHERE order_id=$1 AND variant_id IS NOT NULL GROUP BY variant_id) agg
			WHERE v.id=agg.variant_id`, orderID); err != nil {
			return Order{}, err
		}
		if err := logOrderInventory(ctx, tx, orderID, code, actor, "Nhập kho hàng trả đơn "+code, false); err != nil {
			return Order{}, err
		}
	case orders.StatusPaid:
		paymentStatus = "paid"
	}
	if _, err := tx.Exec(ctx, `UPDATE orders SET status=$2, payment_status=$3, updated_at=now() WHERE id=$1`,
		orderID, to, paymentStatus); err != nil {
		return Order{}, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO order_timeline(order_id,status,actor,reason,is_internal) VALUES($1,$2,$3,$4,$5)`,
		orderID, to, actor, reason, internal); err != nil {
		return Order{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Order{}, err
	}
	return s.GetOrderByCode(ctx, code, true)
}

func logOrderInventory(ctx context.Context, tx pgx.Tx, orderID int64, code, actor, reason string, outbound bool) error {
	rows, err := tx.Query(ctx, `SELECT variant_id, sum(quantity) FROM order_items WHERE order_id=$1 AND variant_id IS NOT NULL GROUP BY variant_id`, orderID)
	if err != nil {
		return err
	}
	type agg struct {
		id  int64
		qty int
	}
	aggs := []agg{}
	for rows.Next() {
		var a agg
		if err := rows.Scan(&a.id, &a.qty); err != nil {
			rows.Close()
			return err
		}
		aggs = append(aggs, a)
	}
	rows.Close()
	for _, a := range aggs {
		var onHand, reserved int
		_ = tx.QueryRow(ctx, `SELECT stock_on_hand,stock_reserved FROM product_variants WHERE id=$1`, a.id).Scan(&onHand, &reserved)
		deltaOn, deltaRes := a.qty, 0
		if outbound {
			deltaOn, deltaRes = -a.qty, -a.qty
		}
		if _, err := tx.Exec(ctx, `INSERT INTO inventory_logs(variant_id,actor_label,reason,delta_on_hand,delta_reserved,on_hand_after,reserved_after)
			VALUES($1,$2,$3,$4,$5,$6,$7)`, a.id, actor, reason, deltaOn, deltaRes, onHand, reserved); err != nil {
			return err
		}
	}
	return rows.Err()
}
