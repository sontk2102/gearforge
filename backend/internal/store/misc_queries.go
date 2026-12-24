package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"gearforge/backend/internal/checkout"
	"gearforge/backend/internal/inventory"
	"gearforge/backend/internal/platform"
	"gearforge/backend/internal/promotions"

	"github.com/jackc/pgx/v5"
)

func randomToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ---- Users ----

func (s *Store) CreateUser(ctx context.Context, email, hash, name, phone string, roles []string) (User, error) {
	var u User
	err := s.Pool.QueryRow(ctx, `INSERT INTO users(email,password_hash,name,phone) VALUES($1,$2,$3,$4)
		RETURNING id,email,name,phone,is_active,created_at`, strings.ToLower(email), hash, name, phone).
		Scan(&u.ID, &u.Email, &u.Name, &u.Phone, &u.IsActive, &u.CreatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "users_email_key") || strings.Contains(err.Error(), "duplicate") {
			return u, platform.Conflict("Email đã được đăng ký")
		}
		return u, err
	}
	for _, r := range roles {
		_, _ = s.Pool.Exec(ctx, `INSERT INTO user_roles(user_id,role) VALUES($1,$2) ON CONFLICT DO NOTHING`, u.ID, r)
	}
	u.Roles = roles
	return u, nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := s.Pool.QueryRow(ctx, `SELECT id,email,password_hash,name,phone,is_active,created_at FROM users WHERE lower(email)=lower($1)`, email).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Phone, &u.IsActive, &u.CreatedAt)
	if err == pgx.ErrNoRows {
		return u, platform.NotFound("Không tìm thấy người dùng")
	}
	if err != nil {
		return u, err
	}
	u.Roles, err = s.UserRoles(ctx, u.ID)
	return u, err
}

func (s *Store) GetUserByID(ctx context.Context, id int64) (User, error) {
	var u User
	err := s.Pool.QueryRow(ctx, `SELECT id,email,name,phone,is_active,created_at FROM users WHERE id=$1`, id).
		Scan(&u.ID, &u.Email, &u.Name, &u.Phone, &u.IsActive, &u.CreatedAt)
	if err == pgx.ErrNoRows {
		return u, platform.NotFound("Không tìm thấy người dùng")
	}
	if err != nil {
		return u, err
	}
	u.Roles, err = s.UserRoles(ctx, u.ID)
	if u.Roles == nil {
		u.Roles = []string{}
	}
	return u, err
}

func (s *Store) UserRoles(ctx context.Context, userID int64) ([]string, error) {
	rows, err := s.Pool.Query(ctx, `SELECT role FROM user_roles WHERE user_id=$1 ORDER BY role`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ---- Cart ----

// GetOrCreateCart resolves member cart (userID>0) or guest cart by token.
// Returns cart and the token to send back to guest clients.
func (s *Store) GetOrCreateCart(ctx context.Context, userID int64, token string) (Cart, error) {
	var cartID int64
	var cartToken *string
	if userID > 0 {
		err := s.Pool.QueryRow(ctx, `INSERT INTO carts(user_id) VALUES($1)
			ON CONFLICT(user_id) WHERE user_id IS NOT NULL DO UPDATE SET updated_at=now()
			RETURNING id, token`, userID).Scan(&cartID, &cartToken)
		if err != nil {
			return Cart{}, err
		}
	} else {
		if token != "" {
			err := s.Pool.QueryRow(ctx, `SELECT id, token FROM carts WHERE token=$1 AND user_id IS NULL`, token).Scan(&cartID, &cartToken)
			if err != nil && err != pgx.ErrNoRows {
				return Cart{}, err
			}
		}
		if cartID == 0 {
			t := randomToken()
			err := s.Pool.QueryRow(ctx, `INSERT INTO carts(token) VALUES($1) RETURNING id, token`, t).Scan(&cartID, &cartToken)
			if err != nil {
				return Cart{}, err
			}
		}
	}
	return s.loadCart(ctx, cartID)
}

// GetCart loads a cart by ID (after mutations).
func (s *Store) GetCart(ctx context.Context, cartID int64) (Cart, error) {
	return s.loadCart(ctx, cartID)
}

func (s *Store) loadCart(ctx context.Context, cartID int64) (Cart, error) {
	cart := Cart{ID: cartID, Items: []CartItem{}}
	var token *string
	_ = s.Pool.QueryRow(ctx, `SELECT token FROM carts WHERE id=$1`, cartID).Scan(&token)
	if token != nil {
		cart.Token = *token
	}
	rows, err := s.Pool.Query(ctx, `SELECT ci.variant_id, p.id, p.slug, p.name, v.name, v.sku, p.image_url,
		v.price, fsi.sale_price, ci.quantity, v.stock_on_hand, v.stock_reserved
		FROM cart_items ci
		JOIN product_variants v ON v.id=ci.variant_id
		JOIN products p ON p.id=v.product_id
		LEFT JOIN flash_sale_items fsi ON fsi.variant_id=v.id
		LEFT JOIN flash_sales fs ON fs.id=fsi.flash_sale_id AND fs.is_active AND fs.starts_at<=now() AND fs.ends_at>now() AND fsi.sold_count<fsi.quota
		WHERE ci.cart_id=$1 ORDER BY ci.variant_id`, cartID)
	if err != nil {
		return cart, err
	}
	defer rows.Close()
	seen := map[int64]bool{}
	for rows.Next() {
		var it CartItem
		var onHand, reserved int
		if err := rows.Scan(&it.VariantID, &it.ProductID, &it.ProductSlug, &it.ProductName, &it.VariantName,
			&it.SKU, &it.ImageURL, &it.Price, &it.FlashPrice, &it.Quantity, &onHand, &reserved); err != nil {
			return cart, err
		}
		if seen[it.VariantID] {
			continue
		}
		seen[it.VariantID] = true
		it.Available = inventory.Available(onHand, reserved)
		it.EffectivePrice = it.Price
		if it.FlashPrice != nil {
			it.EffectivePrice = *it.FlashPrice
		}
		it.LineTotal = it.EffectivePrice * int64(it.Quantity)
		cart.Items = append(cart.Items, it)
		cart.Subtotal += it.LineTotal
		cart.ItemCount += it.Quantity
	}
	if err := rows.Err(); err != nil {
		return cart, err
	}
	cart.ShippingFee = checkout.ShippingFee(cart.Subtotal)
	cart.Total = cart.Subtotal + cart.ShippingFee
	return cart, nil
}

func (s *Store) AddCartItem(ctx context.Context, cartID, variantID int64, qty int) error {
	if qty <= 0 {
		qty = 1
	}
	var available int
	err := s.Pool.QueryRow(ctx, `SELECT GREATEST(stock_on_hand-stock_reserved,0) FROM product_variants WHERE id=$1 AND is_active`, variantID).Scan(&available)
	if err == pgx.ErrNoRows {
		return platform.NotFound("Không tìm thấy biến thể sản phẩm")
	}
	if err != nil {
		return err
	}
	if available <= 0 {
		return platform.Unprocessable("Sản phẩm đã hết hàng")
	}
	_, err = s.Pool.Exec(ctx, `INSERT INTO cart_items(cart_id,variant_id,quantity) VALUES($1,$2,$3)
		ON CONFLICT(cart_id,variant_id) DO UPDATE SET quantity=LEAST(cart_items.quantity+EXCLUDED.quantity, $4)`,
		cartID, variantID, qty, available)
	return err
}

func (s *Store) SetCartItem(ctx context.Context, cartID, variantID int64, qty int) error {
	if qty <= 0 {
		_, err := s.Pool.Exec(ctx, `DELETE FROM cart_items WHERE cart_id=$1 AND variant_id=$2`, cartID, variantID)
		return err
	}
	var available int
	err := s.Pool.QueryRow(ctx, `SELECT GREATEST(stock_on_hand-stock_reserved,0) FROM product_variants WHERE id=$1`, variantID).Scan(&available)
	if err == pgx.ErrNoRows {
		return platform.NotFound("Không tìm thấy biến thể sản phẩm")
	}
	if err != nil {
		return err
	}
	if qty > available {
		qty = available
	}
	if qty <= 0 {
		return platform.Unprocessable("Sản phẩm đã hết hàng")
	}
	_, err = s.Pool.Exec(ctx, `INSERT INTO cart_items(cart_id,variant_id,quantity) VALUES($1,$2,$3)
		ON CONFLICT(cart_id,variant_id) DO UPDATE SET quantity=EXCLUDED.quantity`, cartID, variantID, qty)
	return err
}

func (s *Store) RemoveCartItem(ctx context.Context, cartID, variantID int64) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM cart_items WHERE cart_id=$1 AND variant_id=$2`, cartID, variantID)
	return err
}

// MergeGuestCartIntoUser merges guest cart items into the member cart (capped by stock).
func (s *Store) MergeGuestCartIntoUser(ctx context.Context, userID int64, guestToken string) error {
	if guestToken == "" {
		return nil
	}
	var guestID int64
	err := s.Pool.QueryRow(ctx, `SELECT id FROM carts WHERE token=$1 AND user_id IS NULL`, guestToken).Scan(&guestID)
	if err == pgx.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	member, err := s.GetOrCreateCart(ctx, userID, "")
	if err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `INSERT INTO cart_items(cart_id,variant_id,quantity)
		SELECT $1, ci.variant_id, LEAST(ci.quantity, GREATEST(v.stock_on_hand-v.stock_reserved,0))
		FROM cart_items ci JOIN product_variants v ON v.id=ci.variant_id
		WHERE ci.cart_id=$2 AND v.stock_on_hand>v.stock_reserved
		ON CONFLICT(cart_id,variant_id) DO UPDATE SET quantity=LEAST(cart_items.quantity+EXCLUDED.quantity,
		  (SELECT GREATEST(stock_on_hand-stock_reserved,0) FROM product_variants WHERE id=cart_items.variant_id))`,
		member.ID, guestID)
	if err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `DELETE FROM carts WHERE id=$1`, guestID)
	return err
}

// CartItemsForCheckout returns variant quantities in a cart.
func (s *Store) CartQuantities(ctx context.Context, cartID int64) (map[int64]int, error) {
	rows, err := s.Pool.Query(ctx, `SELECT variant_id, quantity FROM cart_items WHERE cart_id=$1`, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]int{}
	for rows.Next() {
		var id int64
		var q int
		if err := rows.Scan(&id, &q); err != nil {
			return nil, err
		}
		out[id] = q
	}
	return out, rows.Err()
}

func (s *Store) ClearCart(ctx context.Context, cartID int64) {
	_, _ = s.Pool.Exec(ctx, `DELETE FROM cart_items WHERE cart_id=$1`, cartID)
}

// ---- Vouchers / flash sales ----

func scanVoucher(row pgx.Row) (Voucher, error) {
	var v Voucher
	err := row.Scan(&v.ID, &v.Code, &v.Description, &v.Type, &v.Value, &v.MaxDiscount, &v.MinOrder,
		&v.StartsAt, &v.EndsAt, &v.UsageLimit, &v.UsedCount, &v.IsActive, &v.CreatedAt)
	return v, err
}

const voucherCols = `id,code,description,type,value,max_discount,min_order,starts_at,ends_at,usage_limit,used_count,is_active,created_at`

func (v Voucher) ToPromo() promotions.Voucher {
	return promotions.Voucher{ID: v.ID, Code: v.Code, Type: v.Type, Value: v.Value, MaxDiscount: v.MaxDiscount,
		MinOrder: v.MinOrder, StartsAt: v.StartsAt, EndsAt: v.EndsAt, UsageLimit: v.UsageLimit,
		UsedCount: v.UsedCount, IsActive: v.IsActive}
}

func (s *Store) ListVouchers(ctx context.Context, onlyAvailable bool) ([]Voucher, error) {
	q := `SELECT ` + voucherCols + ` FROM vouchers`
	if onlyAvailable {
		q += ` WHERE is_active AND (starts_at IS NULL OR starts_at<=now()) AND (ends_at IS NULL OR ends_at>now())
			AND (usage_limit=0 OR used_count<usage_limit)`
	}
	q += ` ORDER BY id`
	rows, err := s.Pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Voucher{}
	for rows.Next() {
		v, err := scanVoucher(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) GetVoucherByCode(ctx context.Context, code string) (Voucher, error) {
	v, err := scanVoucher(s.Pool.QueryRow(ctx, `SELECT `+voucherCols+` FROM vouchers WHERE upper(code)=upper($1)`, code))
	if err == pgx.ErrNoRows {
		return v, platform.NotFound("Mã giảm giá không tồn tại")
	}
	return v, err
}

func (s *Store) CurrentFlashSale(ctx context.Context) (*FlashSale, error) {
	var fs FlashSale
	err := s.Pool.QueryRow(ctx, `SELECT id,name,starts_at,ends_at,is_active FROM flash_sales
		WHERE is_active AND starts_at<=now() AND ends_at>now() ORDER BY ends_at LIMIT 1`).
		Scan(&fs.ID, &fs.Name, &fs.StartsAt, &fs.EndsAt, &fs.IsActive)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	fs.ServerNow = time.Now()
	items, err := s.FlashSaleItems(ctx, fs.ID)
	if err != nil {
		return nil, err
	}
	fs.Items = items
	return &fs, nil
}

func (s *Store) FlashSaleItems(ctx context.Context, flashSaleID int64) ([]FlashSaleItem, error) {
	rows, err := s.Pool.Query(ctx, `SELECT fsi.id,fsi.variant_id,p.id,p.slug,p.name,v.name,v.sku,p.image_url,
		v.price,fsi.sale_price,fsi.quota,fsi.sold_count,GREATEST(v.stock_on_hand-v.stock_reserved,0)
		FROM flash_sale_items fsi JOIN product_variants v ON v.id=fsi.variant_id
		JOIN products p ON p.id=v.product_id WHERE fsi.flash_sale_id=$1 ORDER BY fsi.id`, flashSaleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FlashSaleItem{}
	for rows.Next() {
		var it FlashSaleItem
		if err := rows.Scan(&it.ID, &it.VariantID, &it.ProductID, &it.ProductSlug, &it.ProductName, &it.VariantName,
			&it.SKU, &it.ImageURL, &it.Price, &it.SalePrice, &it.Quota, &it.SoldCount, &it.Available); err != nil {
			return nil, err
		}
		it.QuotaLeft = it.Quota - it.SoldCount
		if it.QuotaLeft < 0 {
			it.QuotaLeft = 0
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// PriceCart computes flash/non-flash totals for arbitrary items (no reservation).
// Used by voucher validation; checkout recomputes inside its transaction.
func (s *Store) PriceCart(ctx context.Context, items map[int64]int) (promotions.CartTotals, error) {
	var totals promotions.CartTotals
	for variantID, qty := range items {
		var price int64
		var flashPrice *int64
		var quotaLeft *int
		err := s.Pool.QueryRow(ctx, `SELECT v.price, fsi.sale_price,
			CASE WHEN fsi.id IS NULL THEN NULL ELSE GREATEST(fsi.quota-fsi.sold_count,0) END
			FROM product_variants v
			LEFT JOIN flash_sale_items fsi ON fsi.variant_id=v.id
			LEFT JOIN flash_sales fs ON fs.id=fsi.flash_sale_id AND fs.is_active AND fs.starts_at<=now() AND fs.ends_at>now()
			WHERE v.id=$1 AND v.is_active`, variantID).Scan(&price, &flashPrice, &quotaLeft)
		if err == pgx.ErrNoRows {
			return totals, platform.NotFound("Không tìm thấy biến thể sản phẩm")
		}
		if err != nil {
			return totals, err
		}
		flashQty := 0
		if flashPrice != nil && quotaLeft != nil {
			flashQty = promotions.FlashQty(qty, *quotaLeft)
		}
		totals.FlashTotal += int64(flashQty) * valueOr(flashPrice, price)
		totals.NonFlashTotal += int64(qty-flashQty) * price
	}
	totals.ShippingFee = checkout.ShippingFee(totals.MerchandiseTotal())
	return totals, nil
}

func valueOr(p *int64, def int64) int64 {
	if p == nil {
		return def
	}
	return *p
}

// ---- Wishlist ----

func (s *Store) Wishlist(ctx context.Context, userID int64) ([]Product, error) {
	rows, err := s.Pool.Query(ctx, `SELECT `+productCols+` FROM wishlist w
		JOIN products p ON p.id=w.product_id JOIN categories c ON c.id=p.category_id
		WHERE w.user_id=$1 ORDER BY w.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) AddWishlist(ctx context.Context, userID, productID int64) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO wishlist(user_id,product_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, userID, productID)
	if err != nil && strings.Contains(err.Error(), "foreign key") {
		return platform.NotFound("Không tìm thấy sản phẩm")
	}
	return err
}

func (s *Store) RemoveWishlist(ctx context.Context, userID, productID int64) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM wishlist WHERE user_id=$1 AND product_id=$2`, userID, productID)
	return err
}

// ---- Reviews ----

func (s *Store) ProductReviews(ctx context.Context, slug string) ([]Review, float64, int, error) {
	rows, err := s.Pool.Query(ctx, `SELECT r.id,r.user_id,u.name,r.product_id,p.name,r.order_id,o.code,
		r.rating,r.title,r.body,r.status,r.moderation_reason,r.created_at
		FROM reviews r JOIN users u ON u.id=r.user_id JOIN products p ON p.id=r.product_id
		JOIN orders o ON o.id=r.order_id
		WHERE p.slug=$1 AND r.status='approved' ORDER BY r.created_at DESC`, slug)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()
	out := []Review{}
	sum := 0
	for rows.Next() {
		var r Review
		if err := rows.Scan(&r.ID, &r.UserID, &r.UserName, &r.ProductID, &r.ProductName, &r.OrderID, &r.OrderCode,
			&r.Rating, &r.Title, &r.Body, &r.Status, &r.ModerationReason, &r.CreatedAt); err != nil {
			return nil, 0, 0, err
		}
		sum += r.Rating
		out = append(out, r)
	}
	avg := 0.0
	if len(out) > 0 {
		avg = float64(sum) / float64(len(out))
	}
	return out, avg, len(out), rows.Err()
}

// CreateReview enforces: own delivered order containing the product, one per item.
func (s *Store) CreateReview(ctx context.Context, userID, productID int64, orderCode string, orderID int64, rating int, title, body string) (Review, error) {
	var oid int64
	var status string
	var owner *int64
	q := `SELECT id,status,user_id FROM orders WHERE `
	var arg any
	if orderCode != "" {
		q += "code=$1"
		arg = orderCode
	} else {
		q += "id=$1"
		arg = orderID
	}
	err := s.Pool.QueryRow(ctx, q, arg).Scan(&oid, &status, &owner)
	if err == pgx.ErrNoRows {
		return Review{}, platform.NotFound("Không tìm thấy đơn hàng")
	}
	if err != nil {
		return Review{}, err
	}
	if owner == nil || *owner != userID {
		return Review{}, platform.NotFound("Không tìm thấy đơn hàng")
	}
	if status != "delivered" {
		return Review{}, platform.Unprocessable("Chỉ đánh giá được sau khi đơn đã giao")
	}
	var contains bool
	if err := s.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM order_items WHERE order_id=$1 AND product_id=$2)`, oid, productID).Scan(&contains); err != nil {
		return Review{}, err
	}
	if !contains {
		return Review{}, platform.Unprocessable("Đơn hàng không chứa sản phẩm này")
	}
	var r Review
	err = s.Pool.QueryRow(ctx, `INSERT INTO reviews(user_id,product_id,order_id,rating,title,body)
		VALUES($1,$2,$3,$4,$5,$6) RETURNING id,user_id,product_id,order_id,rating,title,body,status,created_at`,
		userID, productID, oid, rating, title, body).
		Scan(&r.ID, &r.UserID, &r.ProductID, &r.OrderID, &r.Rating, &r.Title, &r.Body, &r.Status, &r.CreatedAt)
	if err != nil && strings.Contains(err.Error(), "duplicate") {
		return r, platform.Conflict("Bạn đã đánh giá sản phẩm này trong đơn hàng")
	}
	return r, err
}
