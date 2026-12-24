package httpapi

import (
	"net/http"
	"sort"
	"strconv"
	"strings"

	"gearforge/backend/internal/platform"
	"gearforge/backend/internal/setupbuilder"
	"gearforge/backend/internal/store"

	"github.com/go-chi/chi/v5"
)

func (s *Server) listCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := s.Store.ListCategories(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeList(w, cats, len(cats), 1, len(cats))
}

func parseProductFilter(r *http.Request, includeHidden bool) store.ProductFilter {
	q := r.URL.Query()
	page, size, _ := platform.Pagination(q.Get("page"), q.Get("page_size"))
	minP, _ := strconv.ParseInt(q.Get("min_price"), 10, 64)
	maxP, _ := strconv.ParseInt(q.Get("max_price"), 10, 64)
	specs := map[string]string{}
	for key, vals := range q {
		if strings.HasPrefix(key, "spec.") && len(vals) > 0 {
			specs[strings.TrimPrefix(key, "spec.")] = vals[0]
		}
		if strings.HasPrefix(key, "spec_") && len(vals) > 0 {
			specs[strings.TrimPrefix(key, "spec_")] = vals[0]
		}
	}
	return store.ProductFilter{
		Query: q.Get("q"), CategorySlug: firstNonEmpty(q.Get("category"), q.Get("category_slug")),
		Brand: q.Get("brand"), MinPrice: minP, MaxPrice: maxP,
		InStock: q.Get("in_stock") == "true" || q.Get("in_stock") == "1",
		Sort:    q.Get("sort"), SpecFilters: specs, Page: page, Size: size, IncludeHidden: includeHidden,
	}
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func (s *Server) listProducts(w http.ResponseWriter, r *http.Request) {
	f := parseProductFilter(r, false)
	products, total, parsed, err := s.Store.ListProducts(r.Context(), f)
	if err != nil {
		writeError(w, err)
		return
	}
	// Spec definitions for filter UI when a category is known.
	resp := map[string]any{
		"data": products, "items": products, "total": total,
		"page": f.Page, "page_size": f.Size,
		"parsed_query": map[string]any{
			"category": parsed.Category, "min_price": parsed.MinPrice,
			"max_price": parsed.MaxPrice, "keywords": parsed.Keywords, "terms": parsed.Terms,
		},
	}
	cat := f.CategorySlug
	if cat == "" {
		cat = parsed.Category
	}
	if cat != "" {
		if defs, err := s.Store.SpecDefinitions(r.Context(), cat); err == nil {
			resp["spec_definitions"] = defs
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) {
	p, err := s.Store.GetProductBySlug(r.Context(), chi.URLParam(r, "slug"), false)
	if err != nil {
		writeError(w, err)
		return
	}
	// Related: same category, others.
	related, _, _, _ := s.Store.ListProducts(r.Context(), store.ProductFilter{
		CategorySlug: p.CategorySlug, Page: 1, Size: 5,
	})
	rel := []store.Product{}
	for _, rp := range related {
		if rp.ID != p.ID && len(rel) < 4 {
			rel = append(rel, rp)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": p, "product": p, "related": rel,
		"id": p.ID, "slug": p.Slug, "name": p.Name, "variants": p.Variants, "specs": p.Specs})
}

func (s *Server) suggest(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if strings.TrimSpace(q) == "" {
		writeList(w, []any{}, 0, 1, 0)
		return
	}
	items, err := s.Store.Suggest(r.Context(), q)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items, "items": items, "suggestions": items, "total": len(items)})
}

func (s *Server) compare(w http.ResponseWriter, r *http.Request) {
	raw := firstNonEmpty(r.URL.Query().Get("ids"), r.URL.Query().Get("slugs"))
	if raw == "" {
		writeError(w, platform.BadRequest("Thiếu tham số ids (ví dụ ?ids=1,2,3)"))
		return
	}
	parts := strings.Split(raw, ",")
	if len(parts) > 3 {
		parts = parts[:3]
	}
	products := []store.Product{}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		var p store.Product
		var err error
		if id, e := strconv.ParseInt(part, 10, 64); e == nil {
			p, err = s.Store.GetProductByID(r.Context(), id)
		} else {
			p, err = s.Store.GetProductBySlug(r.Context(), part, false)
		}
		if err != nil {
			writeError(w, err)
			return
		}
		products = append(products, p)
	}
	// Differences: spec keys whose values are not all equal.
	specVals := map[string]map[int64]string{}
	specLabels := map[string]string{}
	for _, p := range products {
		for _, sp := range p.Specs {
			if specVals[sp.Key] == nil {
				specVals[sp.Key] = map[int64]string{}
			}
			specVals[sp.Key][p.ID] = sp.Value
			specLabels[sp.Key] = sp.Label
		}
	}
	differences := []map[string]any{}
	keys := make([]string, 0, len(specVals))
	for k := range specVals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		vals := specVals[k]
		uniq := map[string]bool{}
		for _, v := range vals {
			uniq[v] = true
		}
		if len(uniq) > 1 {
			differences = append(differences, map[string]any{"key": k, "label": specLabels[k], "values": vals})
		}
	}
	conclusion := ""
	if len(products) > 0 {
		cheapest := products[0]
		bestRated := products[0]
		for _, p := range products[1:] {
			if p.MinPrice < cheapest.MinPrice {
				cheapest = p
			}
			if p.Rating > bestRated.Rating {
				bestRated = p
			}
		}
		conclusion = "Giá tốt nhất: " + cheapest.Name + ". Đánh giá cao nhất: " + bestRated.Name + "."
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data": products, "items": products, "products": products,
		"differences": differences, "conclusion": conclusion,
	})
}

func (s *Server) setupRecommend(w http.ResponseWriter, r *http.Request) {
	var in setupbuilder.Input
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	candidates, err := s.Store.SetupCandidates(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	res := setupbuilder.Recommend(in, candidates)
	items := []map[string]any{}
	for _, pick := range res.Picks {
		alts := []map[string]any{}
		for _, a := range pick.Alternatives {
			alts = append(alts, candidateJSON(a))
		}
		item := candidateJSON(pick.Item)
		item["category_slug"] = pick.CategorySlug
		item["category_name"] = pick.CategoryName
		item["reason"] = pick.Reason
		item["alternatives"] = alts
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data": items, "items": items, "combo": items,
		"total": res.Total, "total_price": res.Total, "budget": res.Budget,
		"remaining": res.Remaining, "over_budget": res.OverBudget, "over_by": res.OverBy,
		"downgrade_hints": res.DowngradeHints, "skipped_owned": res.SkippedOwned,
		"input": in,
	})
}

func candidateJSON(c setupbuilder.Candidate) map[string]any {
	return map[string]any{
		"product_id": c.ProductID, "variant_id": c.VariantID, "slug": c.Slug, "name": c.Name,
		"brand": c.Brand, "category_slug": c.CategorySlug, "category_name": c.CategoryName,
		"image_url": c.ImageURL, "price": c.Price, "available": c.Available, "rating": c.Rating,
	}
}
