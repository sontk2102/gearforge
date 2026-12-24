package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gearforge/backend/internal/catalog"
	"gearforge/backend/internal/inventory"
	"gearforge/backend/internal/platform"
	"gearforge/backend/internal/setupbuilder"

	"github.com/jackc/pgx/v5"
)

const productCols = `p.id, p.slug, p.name, p.brand, p.category_id, c.slug, c.name,
	p.description, p.suitable_for, p.not_suitable_for, p.warranty, p.origin_type, p.in_box,
	p.image_url, p.is_active, p.created_at, p.search_text,
	COALESCE((SELECT min(v.price) FROM product_variants v WHERE v.product_id=p.id AND v.is_active),0),
	COALESCE((SELECT max(v.price) FROM product_variants v WHERE v.product_id=p.id AND v.is_active),0),
	COALESCE((SELECT sum(GREATEST(v.stock_on_hand-v.stock_reserved,0)) FROM product_variants v WHERE v.product_id=p.id AND v.is_active),0),
	COALESCE((SELECT avg(r.rating) FROM reviews r WHERE r.product_id=p.id AND r.status='approved'),0),
	(SELECT count(*) FROM reviews r WHERE r.product_id=p.id AND r.status='approved'),
	COALESCE((SELECT sum(oi.quantity) FROM order_items oi JOIN orders o ON o.id=oi.order_id WHERE oi.product_id=p.id AND o.status<>'cancelled'),0)`

func scanProduct(row pgx.Row) (Product, error) {
	var p Product
	var rating float64
	err := row.Scan(&p.ID, &p.Slug, &p.Name, &p.Brand, &p.CategoryID, &p.CategorySlug, &p.CategoryName,
		&p.Description, &p.SuitableFor, &p.NotSuitableFor, &p.Warranty, &p.OriginType, &p.InBox,
		&p.ImageURL, &p.IsActive, &p.CreatedAt, &p.SearchText,
		&p.MinPrice, &p.MaxPrice, &p.Available, &rating, &p.ReviewCount, &p.SoldCount)
	p.Rating = rating
	p.InStock = p.Available > 0
	if p.Variants == nil {
		p.Variants = []Variant{}
	}
	if p.Specs == nil {
		p.Specs = []Spec{}
	}
	return p, err
}

func (s *Store) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := s.Pool.Query(ctx, `SELECT c.id,c.slug,c.name,c.description,c.sort_order,
		(SELECT count(*) FROM products p WHERE p.category_id=c.id AND p.is_active)
		FROM categories c ORDER BY c.sort_order, c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.Description, &c.SortOrder, &c.ProductCount); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type ProductFilter struct {
	Query         string
	CategorySlug  string
	Brand         string
	MinPrice      int64
	MaxPrice      int64
	InStock       bool
	Sort          string
	SpecFilters   map[string]string
	Page, Size    int
	IncludeHidden bool
}

// ListProducts applies search parsing (category/price/keywords) + filters.
func (s *Store) ListProducts(ctx context.Context, f ProductFilter) ([]Product, int, catalog.ParsedQuery, error) {
	parsed := catalog.ParseQuery(f.Query)
	where := []string{}
	args := []any{}
	add := func(cond string, val any) {
		args = append(args, val)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if !f.IncludeHidden {
		where = append(where, "p.is_active")
	}
	catSlug := f.CategorySlug
	if catSlug == "" {
		catSlug = parsed.Category
	}
	if catSlug != "" {
		add("c.slug=$%d", catSlug)
	}
	if f.Brand != "" {
		add("lower(p.brand)=lower($%d)", f.Brand)
	}
	minP, maxP := f.MinPrice, f.MaxPrice
	if minP == 0 {
		minP = parsed.MinPrice
	}
	if maxP == 0 {
		maxP = parsed.MaxPrice
	}
	if minP > 0 {
		add("EXISTS(SELECT 1 FROM product_variants v WHERE v.product_id=p.id AND v.is_active AND v.price>=$%d)", minP)
	}
	if maxP > 0 {
		add("EXISTS(SELECT 1 FROM product_variants v WHERE v.product_id=p.id AND v.is_active AND v.price<=$%d)", maxP)
	}
	if f.InStock {
		where = append(where, "EXISTS(SELECT 1 FROM product_variants v WHERE v.product_id=p.id AND v.is_active AND v.stock_on_hand>v.stock_reserved)")
	}
	// Each search term must match (term OR its synonyms) in search_text.
	// Light typo tolerance: also match a term with one char dropped at the end
	// via prefix match when term length >= 5.
	for _, term := range parsed.Terms {
		alts := catalog.ExpandTerm(term)
		conds := []string{}
		for _, alt := range alts {
			args = append(args, "%"+alt+"%")
			conds = append(conds, fmt.Sprintf("p.search_text ILIKE $%d", len(args)))
		}
		if len(term) >= 5 {
			args = append(args, "%"+term[:len(term)-1]+"%")
			conds = append(conds, fmt.Sprintf("p.search_text ILIKE $%d", len(args)))
		}
		where = append(where, "("+strings.Join(conds, " OR ")+")")
	}
	for key, val := range f.SpecFilters {
		args = append(args, key, "%"+catalog.Normalize(val)+"%", "%"+strings.ToLower(val)+"%")
		where = append(where, fmt.Sprintf(`EXISTS(SELECT 1 FROM product_spec_values sv
			JOIN spec_definitions sd ON sd.id=sv.spec_definition_id
			WHERE sv.product_id=p.id AND sd.key=$%d AND (translate(lower(sv.value),
			  'àáảãạăằắẳẵặâầấẩẫậèéẻẽẹêềếểễệìíỉĩịòóỏõọôồốổỗộơờớởỡợùúủũụưừứửữựỳýỷỹỵđ',
			  'aaaaaaaaaaaaaaaaaeeeeeeeeeeeiiiiiooooooooooooooooouuuuuuuuuuuyyyyyyd') LIKE $%d
			  OR lower(sv.value) LIKE $%d))`, len(args)-2, len(args)-1, len(args)))
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = "WHERE " + strings.Join(where, " AND ")
	}
	var total int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM products p JOIN categories c ON c.id=p.category_id `+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, parsed, err
	}
	order := "p.created_at DESC"
	switch f.Sort {
	case "price_asc":
		order = "min_price ASC"
	case "price_desc":
		order = "min_price DESC"
	case "rating":
		order = "rating DESC, review_count DESC"
	case "best_selling", "popular":
		order = "sold_count DESC"
	case "name":
		order = "p.name ASC"
	case "newest":
		order = "p.created_at DESC"
	}
	// Wrap to sort by computed aliases.
	inner := `SELECT ` + productCols + ` AS dummy FROM products p JOIN categories c ON c.id=p.category_id ` + whereSQL
	_ = inner
	q := `SELECT * FROM (SELECT ` + productCols + ` FROM products p JOIN categories c ON c.id=p.category_id ` + whereSQL + `) sub
		ORDER BY ` + orderForSubquery(order) + fmt.Sprintf(" LIMIT %d OFFSET %d", f.Size, (f.Page-1)*f.Size)
	rows, err := s.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, parsed, err
	}
	defer rows.Close()
	out := []Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, 0, parsed, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, parsed, err
	}
	// Attach variants+specs for list cards (small catalog).
	for i := range out {
		if err := s.attachVariantsSpecs(ctx, &out[i]); err != nil {
			return nil, 0, parsed, err
		}
	}
	if f.Query != "" && total == 0 {
		s.RecordSearchTerm(ctx, f.Query, 0)
	} else if f.Query != "" {
		s.RecordSearchTerm(ctx, f.Query, total)
	}
	return out, total, parsed, nil
}

func orderForSubquery(order string) string {
	// Column positions in productCols: map aliases to ordinal positions.
	repl := map[string]string{
		"min_price": "18", "rating": "21", "review_count": "22", "sold_count": "23",
		"p.created_at": "16", "p.name": "3",
	}
	for k, v := range repl {
		order = strings.ReplaceAll(order, k, v)
	}
	return order
}

func (s *Store) attachVariantsSpecs(ctx context.Context, p *Product) error {
	variants, err := s.ListVariants(ctx, p.ID)
	if err != nil {
		return err
	}
	p.Variants = variants
	rows, err := s.Pool.Query(ctx, `SELECT sd.key, sd.label, sd.unit, sv.value
		FROM product_spec_values sv JOIN spec_definitions sd ON sd.id=sv.spec_definition_id
		WHERE sv.product_id=$1 ORDER BY sd.sort_order`, p.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	p.Specs = []Spec{}
	for rows.Next() {
		var sp Spec
		if err := rows.Scan(&sp.Key, &sp.Label, &sp.Unit, &sp.Value); err != nil {
			return err
		}
		p.Specs = append(p.Specs, sp)
	}
	return rows.Err()
}

func (s *Store) ListVariants(ctx context.Context, productID int64) ([]Variant, error) {
	rows, err := s.Pool.Query(ctx, `SELECT v.id,v.product_id,v.sku,v.name,v.price,v.compare_at_price,
		v.stock_on_hand,v.stock_reserved,v.is_active,
		fsi.sale_price, CASE WHEN fsi.id IS NULL THEN NULL ELSE GREATEST(fsi.quota-fsi.sold_count,0) END, fs.ends_at
		FROM product_variants v
		LEFT JOIN flash_sale_items fsi ON fsi.variant_id=v.id
		LEFT JOIN flash_sales fs ON fs.id=fsi.flash_sale_id AND fs.is_active AND fs.starts_at<=now() AND fs.ends_at>now()
		  AND fsi.sold_count<fsi.quota
		WHERE v.product_id=$1 ORDER BY v.price, v.id`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Variant{}
	seen := map[int64]bool{}
	for rows.Next() {
		var v Variant
		var flashPrice *int64
		var quotaLeft *int
		var flashEnds *time.Time
		if err := rows.Scan(&v.ID, &v.ProductID, &v.SKU, &v.Name, &v.Price, &v.CompareAtPrice,
			&v.StockOnHand, &v.StockReserved, &v.IsActive, &flashPrice, &quotaLeft, &flashEnds); err != nil {
			return nil, err
		}
		if seen[v.ID] {
			continue // multiple flash rows; keep first live one
		}
		seen[v.ID] = true
		v.Available = inventory.Available(v.StockOnHand, v.StockReserved)
		v.InStock = v.Available > 0 && v.IsActive
		if flashPrice != nil && flashEnds != nil {
			v.FlashPrice = flashPrice
			v.FlashQuotaLeft = quotaLeft
			v.FlashEndsAt = flashEnds
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) GetProductBySlug(ctx context.Context, slug string, includeHidden bool) (Product, error) {
	q := `SELECT ` + productCols + ` FROM products p JOIN categories c ON c.id=p.category_id WHERE p.slug=$1`
	if !includeHidden {
		q += " AND p.is_active"
	}
	p, err := scanProduct(s.Pool.QueryRow(ctx, q, slug))
	if err != nil {
		if err == pgx.ErrNoRows {
			return p, platform.NotFound("Không tìm thấy sản phẩm")
		}
		return p, err
	}
	if err := s.attachVariantsSpecs(ctx, &p); err != nil {
		return p, err
	}
	return p, nil
}

func (s *Store) GetProductByID(ctx context.Context, id int64) (Product, error) {
	p, err := scanProduct(s.Pool.QueryRow(ctx, `SELECT `+productCols+` FROM products p JOIN categories c ON c.id=p.category_id WHERE p.id=$1`, id))
	if err != nil {
		if err == pgx.ErrNoRows {
			return p, platform.NotFound("Không tìm thấy sản phẩm")
		}
		return p, err
	}
	if err := s.attachVariantsSpecs(ctx, &p); err != nil {
		return p, err
	}
	return p, nil
}

func (s *Store) RecordSearchTerm(ctx context.Context, term string, results int) {
	_, _ = s.Pool.Exec(ctx, `INSERT INTO search_terms(term,normalized_term,results_count)
		VALUES($1,$2,$3) ON CONFLICT(term) DO UPDATE SET results_count=EXCLUDED.results_count,
		search_count=search_terms.search_count+1, last_searched_at=now()`,
		term, catalog.Normalize(term), results)
}

type SuggestItem struct {
	Type  string `json:"type"`
	Label string `json:"label"`
	Slug  string `json:"slug,omitempty"`
	Price int64  `json:"price,omitempty"`
	Image string `json:"image_url,omitempty"`
}

func (s *Store) Suggest(ctx context.Context, q string) ([]SuggestItem, error) {
	products, _, _, err := s.ListProducts(ctx, ProductFilter{Query: q, Page: 1, Size: 6})
	if err != nil {
		return nil, err
	}
	out := []SuggestItem{}
	for _, p := range products {
		out = append(out, SuggestItem{Type: "product", Label: p.Name, Slug: p.Slug, Price: p.MinPrice, Image: p.ImageURL})
	}
	cats, err := s.ListCategories(ctx)
	if err == nil {
		nq := catalog.Normalize(q)
		for _, c := range cats {
			if strings.Contains(catalog.Normalize(c.Name), nq) || strings.Contains(c.Slug, strings.ReplaceAll(nq, " ", "-")) {
				out = append(out, SuggestItem{Type: "category", Label: c.Name, Slug: c.Slug})
			}
		}
	}
	return out, nil
}

// SetupCandidates returns cheapest in-stock variant per product.
func (s *Store) SetupCandidates(ctx context.Context) ([]setupbuilder.Candidate, error) {
	rows, err := s.Pool.Query(ctx, `SELECT p.id, v.id, p.slug, p.name, p.brand, c.slug, c.name, p.image_url,
		v.price, GREATEST(v.stock_on_hand-v.stock_reserved,0),
		COALESCE((SELECT avg(r.rating) FROM reviews r WHERE r.product_id=p.id AND r.status='approved'),0),
		p.search_text, p.suitable_for
		FROM products p JOIN categories c ON c.id=p.category_id
		JOIN LATERAL (SELECT * FROM product_variants vv WHERE vv.product_id=p.id AND vv.is_active ORDER BY vv.price LIMIT 1) v ON TRUE
		WHERE p.is_active`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []setupbuilder.Candidate{}
	for rows.Next() {
		var c setupbuilder.Candidate
		if err := rows.Scan(&c.ProductID, &c.VariantID, &c.Slug, &c.Name, &c.Brand, &c.CategorySlug, &c.CategoryName,
			&c.ImageURL, &c.Price, &c.Available, &c.Rating, &c.SearchText, &c.SuitableFor); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) SpecDefinitions(ctx context.Context, categorySlug string) ([]Spec, error) {
	rows, err := s.Pool.Query(ctx, `SELECT sd.key, sd.label, sd.unit, '' FROM spec_definitions sd
		JOIN categories c ON c.id=sd.category_id WHERE ($1='' OR c.slug=$1) ORDER BY c.sort_order, sd.sort_order`, categorySlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Spec{}
	for rows.Next() {
		var sp Spec
		if err := rows.Scan(&sp.Key, &sp.Label, &sp.Unit, &sp.Value); err != nil {
			return nil, err
		}
		out = append(out, sp)
	}
	return out, rows.Err()
}
