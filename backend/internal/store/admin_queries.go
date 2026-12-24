package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gearforge/backend/internal/catalog"
	"gearforge/backend/internal/platform"

	"github.com/jackc/pgx/v5"
)

// ---- Dashboard ----

func (s *Store) Dashboard(ctx context.Context) (map[string]any, error) {
	d := map[string]any{}
	scan := func(key, q string, args ...any) error {
		var v int64
		if err := s.Pool.QueryRow(ctx, q, args...).Scan(&v); err != nil {
			return err
		}
		d[key] = v
		return nil
	}
	queries := []struct{ key, q string }{
		{"revenue_today", `SELECT COALESCE(sum(total),0) FROM orders WHERE status<>'cancelled' AND created_at>=date_trunc('day',now())`},
		{"revenue_7d", `SELECT COALESCE(sum(total),0) FROM orders WHERE status<>'cancelled' AND created_at>=now()-interval '7 days'`},
		{"revenue_30d", `SELECT COALESCE(sum(total),0) FROM orders WHERE status<>'cancelled' AND created_at>=now()-interval '30 days'`},
		{"orders_today", `SELECT count(*) FROM orders WHERE created_at>=date_trunc('day',now())`},
		{"orders_pending", `SELECT count(*) FROM orders WHERE status='pending'`},
		{"orders_packing", `SELECT count(*) FROM orders WHERE status='packing'`},
		{"orders_shipping", `SELECT count(*) FROM orders WHERE status='shipping'`},
		{"failed_payments", `SELECT count(*) FROM payments WHERE status='failed'`},
		{"reviews_pending", `SELECT count(*) FROM reviews WHERE status='pending'`},
		{"low_stock_count", `SELECT count(*) FROM product_variants WHERE is_active AND stock_on_hand-stock_reserved<=5`},
		{"products_total", `SELECT count(*) FROM products WHERE is_active`},
		{"users_total", `SELECT count(*) FROM users`},
		{"zero_result_searches", `SELECT count(*) FROM search_terms WHERE results_count=0`},
	}
	for _, q := range queries {
		if err := scan(q.key, q.q); err != nil {
			return nil, err
		}
	}
	// Work queues with deep links to filtered admin lists.
	d["queues"] = []map[string]any{
		{"key": "pending_orders", "label": "Đơn chờ xác nhận", "count": d["orders_pending"], "path": "/admin/orders?status=pending"},
		{"key": "packing_orders", "label": "Đơn đang đóng gói", "count": d["orders_packing"], "path": "/admin/orders?status=packing"},
		{"key": "failed_payments", "label": "Thanh toán giả lập thất bại", "count": d["failed_payments"], "path": "/admin/orders?status=pending"},
		{"key": "pending_reviews", "label": "Review chờ duyệt", "count": d["reviews_pending"], "path": "/admin/reviews?status=pending"},
		{"key": "low_stock", "label": "Sắp hết hàng", "count": d["low_stock_count"], "path": "/admin/products?low_stock=1"},
		{"key": "zero_search", "label": "Tìm kiếm 0 kết quả", "count": d["zero_result_searches"], "path": "/admin/search-terms"},
	}
	// Flash sale progress
	if fs, err := s.CurrentFlashSale(ctx); err == nil && fs != nil {
		sold, quota := 0, 0
		for _, it := range fs.Items {
			sold += it.SoldCount
			quota += it.Quota
		}
		d["flash_sale"] = map[string]any{"id": fs.ID, "name": fs.Name, "ends_at": fs.EndsAt, "sold": sold, "quota": quota, "items": fs.Items}
	} else {
		d["flash_sale"] = nil
	}
	// Vouchers near limit
	vrows, err := s.Pool.Query(ctx, `SELECT code, used_count, usage_limit FROM vouchers
		WHERE is_active AND usage_limit>0 AND used_count>=usage_limit*0.8 ORDER BY used_count DESC LIMIT 5`)
	if err == nil {
		defer vrows.Close()
		near := []map[string]any{}
		for vrows.Next() {
			var code string
			var used, limit int
			if err := vrows.Scan(&code, &used, &limit); err == nil {
				near = append(near, map[string]any{"code": code, "used_count": used, "usage_limit": limit})
			}
		}
		d["vouchers_near_limit"] = near
	}
	// Top products
	trows, err := s.Pool.Query(ctx, `SELECT oi.product_name, sum(oi.quantity), sum(oi.line_total)
		FROM order_items oi JOIN orders o ON o.id=oi.order_id WHERE o.status<>'cancelled'
		GROUP BY oi.product_name ORDER BY sum(oi.quantity) DESC LIMIT 5`)
	if err == nil {
		defer trows.Close()
		top := []map[string]any{}
		for trows.Next() {
			var name string
			var qty, revenue int64
			if err := trows.Scan(&name, &qty, &revenue); err == nil {
				top = append(top, map[string]any{"product_name": name, "quantity": qty, "revenue": revenue})
			}
		}
		d["top_products"] = top
	}
	// Top zero-result searches
	zrows, err := s.Pool.Query(ctx, `SELECT term, search_count FROM search_terms WHERE results_count=0 ORDER BY search_count DESC LIMIT 5`)
	if err == nil {
		defer zrows.Close()
		zero := []map[string]any{}
		for zrows.Next() {
			var term string
			var count int
			if err := zrows.Scan(&term, &count); err == nil {
				zero = append(zero, map[string]any{"term": term, "search_count": count})
			}
		}
		d["top_zero_searches"] = zero
	}
	// Low stock variants
	lrows, err := s.Pool.Query(ctx, `SELECT v.id, p.name, v.sku, v.stock_on_hand, v.stock_reserved
		FROM product_variants v JOIN products p ON p.id=v.product_id
		WHERE v.is_active AND v.stock_on_hand-v.stock_reserved<=5
		ORDER BY v.stock_on_hand-v.stock_reserved LIMIT 10`)
	if err == nil {
		defer lrows.Close()
		low := []map[string]any{}
		for lrows.Next() {
			var id int64
			var name, sku string
			var onHand, reserved int
			if err := lrows.Scan(&id, &name, &sku, &onHand, &reserved); err == nil {
				low = append(low, map[string]any{"variant_id": id, "product_name": name, "sku": sku,
					"stock_on_hand": onHand, "stock_reserved": reserved, "available": onHand - reserved})
			}
		}
		d["low_stock"] = low
	}
	// Revenue last 7 days by day
	rrows, err := s.Pool.Query(ctx, `SELECT date_trunc('day',created_at)::date, COALESCE(sum(total),0), count(*)
		FROM orders WHERE status<>'cancelled' AND created_at>=now()-interval '7 days'
		GROUP BY 1 ORDER BY 1`)
	if err == nil {
		defer rrows.Close()
		days := []map[string]any{}
		for rrows.Next() {
			var day time.Time
			var revenue, count int64
			if err := rrows.Scan(&day, &revenue, &count); err == nil {
				days = append(days, map[string]any{"date": day.Format("2006-01-02"), "revenue": revenue, "orders": count})
			}
		}
		d["revenue_by_day"] = days
	}
	// Recent orders
	orows, err := s.Pool.Query(ctx, `SELECT `+orderCols+` FROM orders ORDER BY created_at DESC LIMIT 8`)
	if err == nil {
		defer orows.Close()
		recent := []Order{}
		for orows.Next() {
			if o, err := scanOrder(orows); err == nil {
				recent = append(recent, o)
			}
		}
		d["recent_orders"] = recent
	}
	return d, nil
}

// ---- Admin products ----

type ProductInput struct {
	Name, Slug, Brand, CategorySlug, Description, SuitableFor, NotSuitableFor string
	Warranty, OriginType, InBox, ImageURL                                     string
	IsActive                                                                  *bool
	Specs                                                                     map[string]string
	Variants                                                                  []VariantInput
}

type VariantInput struct {
	ID             int64  `json:"id"`
	SKU            string `json:"sku"`
	Name           string `json:"name"`
	Price          *int64 `json:"price"`
	CompareAtPrice *int64 `json:"compare_at_price"`
	StockOnHand    *int   `json:"stock_on_hand"`
	StockDelta     *int   `json:"stock_delta"`
	IsActive       *bool  `json:"is_active"`
}

func (s *Store) CreateProduct(ctx context.Context, in ProductInput) (Product, error) {
	var catID int64
	err := s.Pool.QueryRow(ctx, `SELECT id FROM categories WHERE slug=$1`, in.CategorySlug).Scan(&catID)
	if err == pgx.ErrNoRows {
		return Product{}, platform.BadRequest("Danh mục không tồn tại: " + in.CategorySlug)
	}
	if err != nil {
		return Product{}, err
	}
	slug := in.Slug
	if slug == "" {
		slug = catalog.Slugify(in.Name)
	}
	search := catalog.SearchText(in.Name, in.Brand, in.CategorySlug, in.Description, in.SuitableFor)
	var pid int64
	err = s.Pool.QueryRow(ctx, `INSERT INTO products(category_id,slug,name,brand,description,suitable_for,not_suitable_for,warranty,origin_type,in_box,image_url,search_text)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id`,
		catID, slug, in.Name, in.Brand, in.Description, in.SuitableFor, in.NotSuitableFor,
		coalesce(in.Warranty, "Bảo hành 24 tháng tại GearForge"), coalesce(in.OriginType, "chinh_hang"),
		in.InBox, in.ImageURL, search).Scan(&pid)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			return Product{}, platform.Conflict("Slug sản phẩm đã tồn tại")
		}
		return Product{}, err
	}
	for key, val := range in.Specs {
		_, _ = s.Pool.Exec(ctx, `INSERT INTO product_spec_values(product_id,spec_definition_id,value)
			SELECT $1,id,$3 FROM spec_definitions WHERE category_id=$2 AND key=$4
			ON CONFLICT(product_id,spec_definition_id) DO UPDATE SET value=EXCLUDED.value`, pid, catID, val, key)
	}
	for _, v := range in.Variants {
		price := int64(0)
		if v.Price != nil {
			price = *v.Price
		}
		stock := 0
		if v.StockOnHand != nil {
			stock = *v.StockOnHand
		}
		sku := v.SKU
		if sku == "" {
			sku = strings.ToUpper(catalog.Slugify(in.Name)) + "-" + fmt.Sprint(time.Now().UnixNano()%100000)
		}
		if _, err := s.Pool.Exec(ctx, `INSERT INTO product_variants(product_id,sku,name,price,stock_on_hand) VALUES($1,$2,$3,$4,$5)`,
			pid, sku, v.Name, price, stock); err != nil {
			return Product{}, platform.Conflict("SKU đã tồn tại: " + sku)
		}
	}
	return s.GetProductByID(ctx, pid)
}

func coalesce(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

// UpdateProduct applies non-empty fields; specs upserted.
func (s *Store) UpdateProduct(ctx context.Context, id int64, in ProductInput) (Product, error) {
	existing, err := s.GetProductByID(ctx, id)
	if err != nil {
		return existing, err
	}
	sets := []string{"updated_at=now()"}
	args := []any{}
	add := func(col string, val any) {
		args = append(args, val)
		sets = append(sets, fmt.Sprintf("%s=$%d", col, len(args)))
	}
	if in.Name != "" {
		add("name", in.Name)
	}
	if in.Brand != "" {
		add("brand", in.Brand)
	}
	if in.Description != "" {
		add("description", in.Description)
	}
	if in.SuitableFor != "" {
		add("suitable_for", in.SuitableFor)
	}
	if in.NotSuitableFor != "" {
		add("not_suitable_for", in.NotSuitableFor)
	}
	if in.Warranty != "" {
		add("warranty", in.Warranty)
	}
	if in.OriginType != "" {
		add("origin_type", in.OriginType)
	}
	if in.InBox != "" {
		add("in_box", in.InBox)
	}
	if in.ImageURL != "" {
		add("image_url", in.ImageURL)
	}
	if in.Slug != "" {
		add("slug", in.Slug)
	}
	if in.IsActive != nil {
		add("is_active", *in.IsActive)
	}
	catID := existing.CategoryID
	if in.CategorySlug != "" && in.CategorySlug != existing.CategorySlug {
		if err := s.Pool.QueryRow(ctx, `SELECT id FROM categories WHERE slug=$1`, in.CategorySlug).Scan(&catID); err != nil {
			return existing, platform.BadRequest("Danh mục không tồn tại")
		}
		add("category_id", catID)
	}
	// Rebuild search text from merged values.
	name := coalesce(in.Name, existing.Name)
	search := catalog.SearchText(name, coalesce(in.Brand, existing.Brand), existing.CategorySlug,
		coalesce(in.Description, existing.Description), coalesce(in.SuitableFor, existing.SuitableFor))
	add("search_text", search)
	args = append(args, id)
	q := fmt.Sprintf("UPDATE products SET %s WHERE id=$%d", strings.Join(sets, ","), len(args))
	if _, err := s.Pool.Exec(ctx, q, args...); err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			return existing, platform.Conflict("Slug đã tồn tại")
		}
		return existing, err
	}
	for key, val := range in.Specs {
		_, _ = s.Pool.Exec(ctx, `INSERT INTO product_spec_values(product_id,spec_definition_id,value)
			SELECT $1,id,$3 FROM spec_definitions WHERE category_id=$2 AND key=$4
			ON CONFLICT(product_id,spec_definition_id) DO UPDATE SET value=EXCLUDED.value`, id, catID, val, key)
	}
	// New variants in payload (id=0) are created.
	for _, v := range in.Variants {
		if v.ID != 0 {
			continue
		}
		price := int64(0)
		if v.Price != nil {
			price = *v.Price
		}
		stock := 0
		if v.StockOnHand != nil {
			stock = *v.StockOnHand
		}
		sku := v.SKU
		if sku == "" {
			sku = strings.ToUpper(catalog.Slugify(name)) + "-" + fmt.Sprint(time.Now().UnixNano()%100000)
		}
		_, _ = s.Pool.Exec(ctx, `INSERT INTO product_variants(product_id,sku,name,price,stock_on_hand) VALUES($1,$2,$3,$4,$5)
			ON CONFLICT(sku) DO NOTHING`, id, sku, v.Name, price, stock)
	}
	return s.GetProductByID(ctx, id)
}

// UpdateVariant: caller (httpapi) enforces price vs stock permission.
// Returns before/after for audit + writes inventory log on stock change.
func (s *Store) UpdateVariant(ctx context.Context, id int64, in VariantInput, actorID *int64, actorLabel, reason string) (Variant, map[string]any, error) {
	var before Variant
	err := s.Pool.QueryRow(ctx, `SELECT id,product_id,sku,name,price,compare_at_price,stock_on_hand,stock_reserved,is_active
		FROM product_variants WHERE id=$1`, id).
		Scan(&before.ID, &before.ProductID, &before.SKU, &before.Name, &before.Price, &before.CompareAtPrice,
			&before.StockOnHand, &before.StockReserved, &before.IsActive)
	if err == pgx.ErrNoRows {
		return before, nil, platform.NotFound("Không tìm thấy biến thể")
	}
	if err != nil {
		return before, nil, err
	}
	sets := []string{"updated_at=now()"}
	args := []any{}
	add := func(col string, val any) {
		args = append(args, val)
		sets = append(sets, fmt.Sprintf("%s=$%d", col, len(args)))
	}
	if in.Price != nil {
		if *in.Price < 0 {
			return before, nil, platform.BadRequest("Giá không được âm")
		}
		add("price", *in.Price)
	}
	if in.CompareAtPrice != nil {
		add("compare_at_price", *in.CompareAtPrice)
	}
	newStock := before.StockOnHand
	if in.StockOnHand != nil {
		newStock = *in.StockOnHand
	}
	if in.StockDelta != nil {
		newStock = before.StockOnHand + *in.StockDelta
	}
	if in.StockOnHand != nil || in.StockDelta != nil {
		if newStock < before.StockReserved {
			return before, nil, platform.Unprocessable("Tồn kho thực tế không được nhỏ hơn số đang giữ cho đơn")
		}
		if newStock < 0 {
			return before, nil, platform.BadRequest("Tồn kho không được âm")
		}
		add("stock_on_hand", newStock)
	}
	if in.Name != "" {
		add("name", in.Name)
	}
	if in.SKU != "" {
		add("sku", in.SKU)
	}
	if in.IsActive != nil {
		add("is_active", *in.IsActive)
	}
	args = append(args, id)
	q := fmt.Sprintf("UPDATE product_variants SET %s WHERE id=$%d", strings.Join(sets, ","), len(args))
	if _, err := s.Pool.Exec(ctx, q, args...); err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			return before, nil, platform.Conflict("SKU đã tồn tại")
		}
		return before, nil, err
	}
	if newStock != before.StockOnHand {
		_, _ = s.Pool.Exec(ctx, `INSERT INTO inventory_logs(variant_id,actor_id,actor_label,reason,delta_on_hand,on_hand_after,reserved_after)
			VALUES($1,$2,$3,$4,$5,$6,$7)`, id, actorID, actorLabel, coalesce(reason, "Điều chỉnh tồn kho"),
			newStock-before.StockOnHand, newStock, before.StockReserved)
	}
	var after Variant
	err = s.Pool.QueryRow(ctx, `SELECT id,product_id,sku,name,price,compare_at_price,stock_on_hand,stock_reserved,is_active
		FROM product_variants WHERE id=$1`, id).
		Scan(&after.ID, &after.ProductID, &after.SKU, &after.Name, &after.Price, &after.CompareAtPrice,
			&after.StockOnHand, &after.StockReserved, &after.IsActive)
	after.Available = after.StockOnHand - after.StockReserved
	after.InStock = after.Available > 0
	changes := map[string]any{
		"price_before": before.Price, "price_after": after.Price,
		"stock_before": before.StockOnHand, "stock_after": after.StockOnHand,
	}
	return after, changes, err
}

// ---- Admin orders ----

func (s *Store) AdminListOrders(ctx context.Context, status, search string, page, size int) ([]Order, int, error) {
	where := []string{}
	args := []any{}
	if status != "" {
		args = append(args, status)
		where = append(where, fmt.Sprintf("status=$%d", len(args)))
	}
	if search != "" {
		args = append(args, "%"+search+"%")
		where = append(where, fmt.Sprintf("(code ILIKE $%d OR customer_phone ILIKE $%d OR customer_name ILIKE $%d)", len(args), len(args), len(args)))
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = "WHERE " + strings.Join(where, " AND ")
	}
	var total int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM orders `+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	rows, err := s.Pool.Query(ctx, fmt.Sprintf(`SELECT `+orderCols+` FROM orders %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		whereSQL, len(args)-1, len(args)), args...)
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
		out[i], err = s.attachOrderDetails(ctx, out[i], true)
		if err != nil {
			return nil, 0, err
		}
	}
	return out, total, nil
}

// ---- Admin vouchers / flash sales ----

func (s *Store) UpsertVoucher(ctx context.Context, id int64, v Voucher) (Voucher, error) {
	if id == 0 {
		return scanVoucher(s.Pool.QueryRow(ctx, `INSERT INTO vouchers(code,description,type,value,max_discount,min_order,starts_at,ends_at,usage_limit,is_active)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING `+voucherCols,
			strings.ToUpper(v.Code), v.Description, v.Type, v.Value, v.MaxDiscount, v.MinOrder, v.StartsAt, v.EndsAt, v.UsageLimit, v.IsActive))
	}
	out, err := scanVoucher(s.Pool.QueryRow(ctx, `UPDATE vouchers SET code=$2,description=$3,type=$4,value=$5,max_discount=$6,
		min_order=$7,starts_at=$8,ends_at=$9,usage_limit=$10,is_active=$11,updated_at=now() WHERE id=$1 RETURNING `+voucherCols,
		id, strings.ToUpper(v.Code), v.Description, v.Type, v.Value, v.MaxDiscount, v.MinOrder, v.StartsAt, v.EndsAt, v.UsageLimit, v.IsActive))
	if err == pgx.ErrNoRows {
		return out, platform.NotFound("Không tìm thấy voucher")
	}
	return out, err
}

func (s *Store) ListFlashSales(ctx context.Context) ([]FlashSale, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id,name,starts_at,ends_at,is_active FROM flash_sales ORDER BY starts_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FlashSale{}
	for rows.Next() {
		var fs FlashSale
		if err := rows.Scan(&fs.ID, &fs.Name, &fs.StartsAt, &fs.EndsAt, &fs.IsActive); err != nil {
			return nil, err
		}
		out = append(out, fs)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Items, err = s.FlashSaleItems(ctx, out[i].ID)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

type FlashItemInput struct {
	VariantID int64 `json:"variant_id"`
	SalePrice int64 `json:"sale_price"`
	Quota     int   `json:"quota"`
}

func (s *Store) UpsertFlashSale(ctx context.Context, id int64, name string, startsAt, endsAt time.Time, isActive bool, items []FlashItemInput) (FlashSale, error) {
	var fs FlashSale
	if id == 0 {
		err := s.Pool.QueryRow(ctx, `INSERT INTO flash_sales(name,starts_at,ends_at,is_active) VALUES($1,$2,$3,$4)
			RETURNING id,name,starts_at,ends_at,is_active`, name, startsAt, endsAt, isActive).
			Scan(&fs.ID, &fs.Name, &fs.StartsAt, &fs.EndsAt, &fs.IsActive)
		if err != nil {
			return fs, err
		}
	} else {
		err := s.Pool.QueryRow(ctx, `UPDATE flash_sales SET name=$2,starts_at=$3,ends_at=$4,is_active=$5 WHERE id=$1
			RETURNING id,name,starts_at,ends_at,is_active`, id, name, startsAt, endsAt, isActive).
			Scan(&fs.ID, &fs.Name, &fs.StartsAt, &fs.EndsAt, &fs.IsActive)
		if err == pgx.ErrNoRows {
			return fs, platform.NotFound("Không tìm thấy flash sale")
		}
		if err != nil {
			return fs, err
		}
	}
	for _, it := range items {
		if _, err := s.Pool.Exec(ctx, `INSERT INTO flash_sale_items(flash_sale_id,variant_id,sale_price,quota)
			VALUES($1,$2,$3,$4) ON CONFLICT(flash_sale_id,variant_id)
			DO UPDATE SET sale_price=EXCLUDED.sale_price, quota=EXCLUDED.quota`,
			fs.ID, it.VariantID, it.SalePrice, it.Quota); err != nil {
			return fs, platform.BadRequest("Biến thể flash sale không hợp lệ")
		}
	}
	var err error
	fs.Items, err = s.FlashSaleItems(ctx, fs.ID)
	return fs, err
}

// ---- Admin reviews / users / audit / reports ----

func (s *Store) AdminListReviews(ctx context.Context, status string, page, size int) ([]Review, int, error) {
	where := ""
	args := []any{}
	if status != "" {
		args = append(args, status)
		where = "WHERE r.status=$1"
	}
	var total int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM reviews r `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	rows, err := s.Pool.Query(ctx, fmt.Sprintf(`SELECT r.id,r.user_id,u.name,r.product_id,p.name,r.order_id,o.code,
		r.rating,r.title,r.body,r.status,r.moderation_reason,r.created_at
		FROM reviews r JOIN users u ON u.id=r.user_id JOIN products p ON p.id=r.product_id JOIN orders o ON o.id=r.order_id
		%s ORDER BY r.created_at DESC LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Review{}
	for rows.Next() {
		var r Review
		if err := rows.Scan(&r.ID, &r.UserID, &r.UserName, &r.ProductID, &r.ProductName, &r.OrderID, &r.OrderCode,
			&r.Rating, &r.Title, &r.Body, &r.Status, &r.ModerationReason, &r.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, r)
	}
	return out, total, rows.Err()
}

func (s *Store) ModerateReview(ctx context.Context, id int64, status, reason string) (Review, error) {
	var r Review
	err := s.Pool.QueryRow(ctx, `UPDATE reviews SET status=$2, moderation_reason=$3, updated_at=now() WHERE id=$1
		RETURNING id,user_id,product_id,order_id,rating,title,body,status,moderation_reason,created_at`, id, status, reason).
		Scan(&r.ID, &r.UserID, &r.ProductID, &r.OrderID, &r.Rating, &r.Title, &r.Body, &r.Status, &r.ModerationReason, &r.CreatedAt)
	if err == pgx.ErrNoRows {
		return r, platform.NotFound("Không tìm thấy review")
	}
	return r, err
}

func (s *Store) ListUsers(ctx context.Context, search string, page, size int) ([]User, int, error) {
	where := ""
	args := []any{}
	if search != "" {
		args = append(args, "%"+search+"%")
		where = "WHERE email ILIKE $1 OR name ILIKE $1 OR phone ILIKE $1"
	}
	var total int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM users `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	rows, err := s.Pool.Query(ctx, fmt.Sprintf(`SELECT id,email,name,phone,is_active,created_at FROM users %s
		ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.Phone, &u.IsActive, &u.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	for i := range out {
		out[i].Roles, _ = s.UserRoles(ctx, out[i].ID)
	}
	return out, total, nil
}

func (s *Store) SetUserRoles(ctx context.Context, userID int64, roles []string) (User, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback(ctx)
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1)`, userID).Scan(&exists); err != nil {
		return User{}, err
	}
	if !exists {
		return User{}, platform.NotFound("Không tìm thấy người dùng")
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_roles WHERE user_id=$1`, userID); err != nil {
		return User{}, err
	}
	for _, r := range roles {
		if _, err := tx.Exec(ctx, `INSERT INTO user_roles(user_id,role) VALUES($1,$2) ON CONFLICT DO NOTHING`, userID, r); err != nil {
			return User{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return User{}, err
	}
	return s.GetUserByID(ctx, userID)
}

func (s *Store) AuditLogs(ctx context.Context, page, size int) ([]map[string]any, int, error) {
	var total int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.Pool.Query(ctx, `SELECT id,actor_id,actor_email,action,entity,entity_id,details,reason,created_at
		FROM audit_logs ORDER BY created_at DESC LIMIT $1 OFFSET $2`, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var actorID *int64
		var email, action, entity, entityID, reason string
		var details []byte
		var created time.Time
		if err := rows.Scan(&id, &actorID, &email, &action, &entity, &entityID, &details, &reason, &created); err != nil {
			return nil, 0, err
		}
		var det any
		_ = json.Unmarshal(details, &det)
		out = append(out, map[string]any{"id": id, "actor_id": actorID, "actor_email": email, "action": action,
			"entity": entity, "entity_id": entityID, "details": det, "reason": reason, "created_at": created})
	}
	return out, total, rows.Err()
}

func (s *Store) InventoryLogs(ctx context.Context, page, size int) ([]map[string]any, int, error) {
	var total int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM inventory_logs`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.Pool.Query(ctx, `SELECT il.id,il.variant_id,p.name,v.sku,il.actor_label,il.reason,
		il.delta_on_hand,il.delta_reserved,il.on_hand_after,il.reserved_after,il.created_at
		FROM inventory_logs il JOIN product_variants v ON v.id=il.variant_id JOIN products p ON p.id=v.product_id
		ORDER BY il.created_at DESC LIMIT $1 OFFSET $2`, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, variantID int64
		var name, sku, actor, reason string
		var dOn, dRes, onAfter, resAfter int
		var created time.Time
		if err := rows.Scan(&id, &variantID, &name, &sku, &actor, &reason, &dOn, &dRes, &onAfter, &resAfter, &created); err != nil {
			return nil, 0, err
		}
		out = append(out, map[string]any{"id": id, "variant_id": variantID, "product_name": name, "sku": sku,
			"actor": actor, "reason": reason, "delta_on_hand": dOn, "delta_reserved": dRes,
			"on_hand_after": onAfter, "reserved_after": resAfter, "created_at": created})
	}
	return out, total, rows.Err()
}

func (s *Store) SearchTerms(ctx context.Context, onlyZero bool, page, size int) ([]map[string]any, int, error) {
	where := ""
	if onlyZero {
		where = "WHERE results_count=0"
	}
	var total int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM search_terms `+where).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.Pool.Query(ctx, `SELECT term,normalized_term,results_count,search_count,last_searched_at
		FROM search_terms `+where+` ORDER BY search_count DESC, last_searched_at DESC LIMIT $1 OFFSET $2`, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var term, norm string
		var results, count int
		var last time.Time
		if err := rows.Scan(&term, &norm, &results, &count, &last); err != nil {
			return nil, 0, err
		}
		out = append(out, map[string]any{"term": term, "normalized_term": norm, "results_count": results,
			"search_count": count, "last_searched_at": last})
	}
	return out, total, rows.Err()
}

func (s *Store) ReportsSummary(ctx context.Context) (map[string]any, error) {
	out := map[string]any{}
	// By status
	rows, err := s.Pool.Query(ctx, `SELECT status, count(*), COALESCE(sum(total),0) FROM orders GROUP BY status`)
	if err != nil {
		return nil, err
	}
	byStatus := []map[string]any{}
	for rows.Next() {
		var status string
		var count, revenue int64
		if err := rows.Scan(&status, &count, &revenue); err == nil {
			byStatus = append(byStatus, map[string]any{"status": status, "orders": count, "revenue": revenue})
		}
	}
	rows.Close()
	out["by_status"] = byStatus
	// By category
	crows, err := s.Pool.Query(ctx, `SELECT c.name, COALESCE(sum(oi.quantity),0), COALESCE(sum(oi.line_total),0)
		FROM categories c LEFT JOIN products p ON p.category_id=c.id
		LEFT JOIN order_items oi ON oi.product_id=p.id
		LEFT JOIN orders o ON o.id=oi.order_id AND o.status<>'cancelled'
		GROUP BY c.name, c.sort_order ORDER BY c.sort_order`)
	if err == nil {
		defer crows.Close()
		byCat := []map[string]any{}
		for crows.Next() {
			var name string
			var qty, revenue int64
			if err := crows.Scan(&name, &qty, &revenue); err == nil {
				byCat = append(byCat, map[string]any{"category": name, "quantity": qty, "revenue": revenue})
			}
		}
		out["by_category"] = byCat
	}
	// Revenue 30 days
	rrows, err := s.Pool.Query(ctx, `SELECT date_trunc('day',created_at)::date, COALESCE(sum(total),0), count(*)
		FROM orders WHERE status<>'cancelled' AND created_at>=now()-interval '30 days' GROUP BY 1 ORDER BY 1`)
	if err == nil {
		defer rrows.Close()
		days := []map[string]any{}
		for rrows.Next() {
			var day time.Time
			var revenue, count int64
			if err := rrows.Scan(&day, &revenue, &count); err == nil {
				days = append(days, map[string]any{"date": day.Format("2006-01-02"), "revenue": revenue, "orders": count})
			}
		}
		out["revenue_by_day"] = days
	}
	var totalRevenue, totalOrders, aov int64
	_ = s.Pool.QueryRow(ctx, `SELECT COALESCE(sum(total),0), count(*),
		CASE WHEN count(*)>0 THEN COALESCE(sum(total),0)/count(*) ELSE 0 END
		FROM orders WHERE status<>'cancelled'`).Scan(&totalRevenue, &totalOrders, &aov)
	out["total_revenue"] = totalRevenue
	out["total_orders"] = totalOrders
	out["average_order_value"] = aov
	return out, nil
}

func (s *Store) OrdersForCSV(ctx context.Context) ([]Order, error) {
	rows, err := s.Pool.Query(ctx, `SELECT `+orderCols+` FROM orders ORDER BY created_at DESC LIMIT 5000`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}
