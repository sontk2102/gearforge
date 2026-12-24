package httpapi

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gearforge/backend/internal/admin"
	"gearforge/backend/internal/auth"
	"gearforge/backend/internal/platform"
	"gearforge/backend/internal/store"

	"github.com/go-chi/chi/v5"
)

func (s *Server) audit(r *http.Request, action, entity, entityID, reason string, details any) {
	c := claimsFrom(r)
	var actorID *int64
	email := ""
	if c != nil {
		actorID = &c.UserID
		email = c.Email
	}
	raw := "{}"
	if details != nil {
		if b, err := json.Marshal(details); err == nil {
			raw = string(b)
		}
	}
	s.Store.Audit(r.Context(), actorID, email, action, entity, entityID, reason, raw)
}

func (s *Server) adminDashboard(w http.ResponseWriter, r *http.Request) {
	d, err := s.Store.Dashboard(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	resp := map[string]any{"data": d}
	for k, v := range d {
		resp[k] = v
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) adminListProducts(w http.ResponseWriter, r *http.Request) {
	f := parseProductFilter(r, true)
	products, total, _, err := s.Store.ListProducts(r.Context(), f)
	if err != nil {
		writeError(w, err)
		return
	}
	if r.URL.Query().Get("low_stock") == "1" {
		filtered := []store.Product{}
		for _, p := range products {
			if p.Available <= 5 {
				filtered = append(filtered, p)
			}
		}
		products, total = filtered, len(filtered)
	}
	writeList(w, products, total, f.Page, f.Size)
}

type productRequest struct {
	Name           string               `json:"name"`
	Slug           string               `json:"slug"`
	Brand          string               `json:"brand"`
	CategorySlug   string               `json:"category_slug"`
	Category       string               `json:"category"`
	Description    string               `json:"description"`
	SuitableFor    string               `json:"suitable_for"`
	NotSuitableFor string               `json:"not_suitable_for"`
	Warranty       string               `json:"warranty"`
	OriginType     string               `json:"origin_type"`
	InBox          string               `json:"in_box"`
	ImageURL       string               `json:"image_url"`
	IsActive       *bool                `json:"is_active"`
	Specs          map[string]string    `json:"specs"`
	Variants       []store.VariantInput `json:"variants"`
	Reason         string               `json:"reason"`
}

func (p productRequest) toInput() store.ProductInput {
	return store.ProductInput{
		Name: p.Name, Slug: p.Slug, Brand: p.Brand,
		CategorySlug: firstNonEmpty(p.CategorySlug, p.Category),
		Description:  p.Description, SuitableFor: p.SuitableFor, NotSuitableFor: p.NotSuitableFor,
		Warranty: p.Warranty, OriginType: p.OriginType, InBox: p.InBox, ImageURL: p.ImageURL,
		IsActive: p.IsActive, Specs: p.Specs, Variants: p.Variants,
	}
}

func (s *Server) adminCreateProduct(w http.ResponseWriter, r *http.Request) {
	var in productRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	if in.Name == "" || firstNonEmpty(in.CategorySlug, in.Category) == "" {
		writeError(w, platform.BadRequest("Thiếu tên sản phẩm hoặc danh mục"))
		return
	}
	p, err := s.Store.CreateProduct(r.Context(), in.toInput())
	if err != nil {
		writeError(w, err)
		return
	}
	s.audit(r, "product.create", "product", fmt.Sprint(p.ID), in.Reason, map[string]any{"name": p.Name, "slug": p.Slug})
	writeData(w, http.StatusCreated, p)
}

func (s *Server) adminUpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var in productRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	p, err := s.Store.UpdateProduct(r.Context(), id, in.toInput())
	if err != nil {
		writeError(w, err)
		return
	}
	s.audit(r, "product.update", "product", fmt.Sprint(id), in.Reason, map[string]any{"name": p.Name, "is_active": p.IsActive})
	writeData(w, http.StatusOK, p)
}

func (s *Server) adminHideProduct(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	hidden := false
	p, err := s.Store.UpdateProduct(r.Context(), id, store.ProductInput{IsActive: &hidden})
	if err != nil {
		writeError(w, err)
		return
	}
	s.audit(r, "product.hide", "product", fmt.Sprint(id), "", nil)
	writeData(w, http.StatusOK, p)
}

// adminUpdateVariant: warehouse may change stock but never price (403).
func (s *Server) adminUpdateVariant(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var raw map[string]json.RawMessage
	if err := decodeJSON(r, &raw); err != nil {
		writeError(w, err)
		return
	}
	_, hasPrice := raw["price"]
	_, hasCompare := raw["compare_at_price"]
	_, hasStock := raw["stock_on_hand"]
	_, hasDelta := raw["stock_delta"]
	if (hasPrice || hasCompare) && !admin.Can(c.Roles, admin.PermPriceWrite) {
		writeError(w, platform.Forbidden("Vai trò của bạn không được sửa giá"))
		return
	}
	if (hasStock || hasDelta) && !admin.Can(c.Roles, admin.PermStockWrite) {
		writeError(w, platform.Forbidden("Vai trò của bạn không được sửa tồn kho"))
		return
	}
	if !hasPrice && !hasCompare && !hasStock && !hasDelta &&
		!admin.Can(c.Roles, admin.PermProductsWrite) && !admin.Can(c.Roles, admin.PermStockWrite) {
		writeError(w, platform.Forbidden(""))
		return
	}
	body, _ := json.Marshal(raw)
	var in store.VariantInput
	_ = json.Unmarshal(body, &in)
	reason := ""
	if v, ok := raw["reason"]; ok {
		_ = json.Unmarshal(v, &reason)
	}
	variant, changes, err := s.Store.UpdateVariant(r.Context(), id, in, &c.UserID, c.Email, reason)
	if err != nil {
		writeError(w, err)
		return
	}
	s.audit(r, "variant.update", "variant", fmt.Sprint(id), reason, changes)
	writeData(w, http.StatusOK, variant)
}

func (s *Server) adminListOrders(w http.ResponseWriter, r *http.Request) {
	page, size, _ := platform.Pagination(r.URL.Query().Get("page"), r.URL.Query().Get("page_size"))
	orders, total, err := s.Store.AdminListOrders(r.Context(), r.URL.Query().Get("status"), r.URL.Query().Get("q"), page, size)
	if err != nil {
		writeError(w, err)
		return
	}
	writeList(w, orders, total, page, size)
}

func (s *Server) adminGetOrder(w http.ResponseWriter, r *http.Request) {
	order, err := s.Store.GetOrderByCode(r.Context(), chi.URLParam(r, "code"), true)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, order)
}

func (s *Server) adminOrderStatus(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	var in struct {
		Status     string `json:"status"`
		Reason     string `json:"reason"`
		IsInternal bool   `json:"is_internal"`
		Internal   bool   `json:"internal"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	if in.Status == "" {
		writeError(w, platform.BadRequest("Thiếu trạng thái mới"))
		return
	}
	c := claimsFrom(r)
	order, err := s.Store.ChangeOrderStatus(r.Context(), code, in.Status, c.Email, in.Reason, in.IsInternal || in.Internal)
	if err != nil {
		writeError(w, err)
		return
	}
	s.audit(r, "order.status", "order", code, in.Reason, map[string]any{"status": in.Status})
	writeData(w, http.StatusOK, order)
}

// ---- Vouchers / flash sales admin ----

type voucherRequest struct {
	Code        string     `json:"code"`
	Description string     `json:"description"`
	Type        string     `json:"type"`
	Value       int64      `json:"value"`
	MaxDiscount int64      `json:"max_discount"`
	MinOrder    int64      `json:"min_order"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	UsageLimit  int        `json:"usage_limit"`
	IsActive    *bool      `json:"is_active"`
}

func (v voucherRequest) toVoucher(existing *store.Voucher) store.Voucher {
	out := store.Voucher{Code: v.Code, Description: v.Description, Type: v.Type, Value: v.Value,
		MaxDiscount: v.MaxDiscount, MinOrder: v.MinOrder, StartsAt: v.StartsAt, EndsAt: v.EndsAt,
		UsageLimit: v.UsageLimit, IsActive: true}
	if existing != nil {
		out = *existing
		if v.Code != "" {
			out.Code = v.Code
		}
		if v.Description != "" {
			out.Description = v.Description
		}
		if v.Type != "" {
			out.Type = v.Type
		}
		// Numeric fields: apply when non-zero in payload (PATCH semantics).
		if v.Value != 0 {
			out.Value = v.Value
		}
		if v.MaxDiscount != 0 {
			out.MaxDiscount = v.MaxDiscount
		}
		if v.MinOrder != 0 {
			out.MinOrder = v.MinOrder
		}
		if v.StartsAt != nil {
			out.StartsAt = v.StartsAt
		}
		if v.EndsAt != nil {
			out.EndsAt = v.EndsAt
		}
		if v.UsageLimit != 0 {
			out.UsageLimit = v.UsageLimit
		}
	}
	if v.IsActive != nil {
		out.IsActive = *v.IsActive
	}
	return out
}

func (s *Server) adminListVouchers(w http.ResponseWriter, r *http.Request) {
	vouchers, err := s.Store.ListVouchers(r.Context(), false)
	if err != nil {
		writeError(w, err)
		return
	}
	writeList(w, vouchers, len(vouchers), 1, len(vouchers))
}

func (s *Server) adminCreateVoucher(w http.ResponseWriter, r *http.Request) {
	var in voucherRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	if in.Code == "" || (in.Type != "percent" && in.Type != "fixed" && in.Type != "shipping") {
		writeError(w, platform.BadRequest("Thiếu code hoặc type voucher không hợp lệ"))
		return
	}
	v, err := s.Store.UpsertVoucher(r.Context(), 0, in.toVoucher(nil))
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			writeError(w, platform.Conflict("Mã voucher đã tồn tại"))
			return
		}
		writeError(w, err)
		return
	}
	s.audit(r, "voucher.create", "voucher", fmt.Sprint(v.ID), "", map[string]any{"code": v.Code})
	writeData(w, http.StatusCreated, v)
}

func (s *Server) adminUpdateVoucher(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var in voucherRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	all, _ := s.Store.ListVouchers(r.Context(), false)
	var existing *store.Voucher
	for i := range all {
		if all[i].ID == id {
			existing = &all[i]
		}
	}
	if existing == nil {
		writeError(w, platform.NotFound("Không tìm thấy voucher"))
		return
	}
	v, err := s.Store.UpsertVoucher(r.Context(), id, in.toVoucher(existing))
	if err != nil {
		writeError(w, err)
		return
	}
	s.audit(r, "voucher.update", "voucher", fmt.Sprint(id), "", map[string]any{"code": v.Code, "is_active": v.IsActive})
	writeData(w, http.StatusOK, v)
}

func (s *Server) adminDeleteVoucher(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	all, _ := s.Store.ListVouchers(r.Context(), false)
	for i := range all {
		if all[i].ID == id {
			v := all[i]
			v.IsActive = false
			out, err := s.Store.UpsertVoucher(r.Context(), id, v)
			if err != nil {
				writeError(w, err)
				return
			}
			s.audit(r, "voucher.deactivate", "voucher", fmt.Sprint(id), "", nil)
			writeData(w, http.StatusOK, out)
			return
		}
	}
	writeError(w, platform.NotFound("Không tìm thấy voucher"))
}

type flashSaleRequest struct {
	Name     string                 `json:"name"`
	StartsAt *time.Time             `json:"starts_at"`
	EndsAt   *time.Time             `json:"ends_at"`
	IsActive *bool                  `json:"is_active"`
	Items    []store.FlashItemInput `json:"items"`
}

func (s *Server) adminListFlashSales(w http.ResponseWriter, r *http.Request) {
	sales, err := s.Store.ListFlashSales(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeList(w, sales, len(sales), 1, len(sales))
}

func (s *Server) adminCreateFlashSale(w http.ResponseWriter, r *http.Request) {
	var in flashSaleRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	if in.StartsAt == nil || in.EndsAt == nil || !in.EndsAt.After(*in.StartsAt) {
		writeError(w, platform.BadRequest("Thời gian flash sale không hợp lệ"))
		return
	}
	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}
	fs, err := s.Store.UpsertFlashSale(r.Context(), 0, firstNonEmpty(in.Name, "Flash Sale"), *in.StartsAt, *in.EndsAt, isActive, in.Items)
	if err != nil {
		writeError(w, err)
		return
	}
	s.audit(r, "flash_sale.create", "flash_sale", fmt.Sprint(fs.ID), "", map[string]any{"name": fs.Name})
	writeData(w, http.StatusCreated, fs)
}

func (s *Server) adminUpdateFlashSale(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var in flashSaleRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	sales, _ := s.Store.ListFlashSales(r.Context())
	var existing *store.FlashSale
	for i := range sales {
		if sales[i].ID == id {
			existing = &sales[i]
		}
	}
	if existing == nil {
		writeError(w, platform.NotFound("Không tìm thấy flash sale"))
		return
	}
	name := firstNonEmpty(in.Name, existing.Name)
	starts, ends := existing.StartsAt, existing.EndsAt
	if in.StartsAt != nil {
		starts = *in.StartsAt
	}
	if in.EndsAt != nil {
		ends = *in.EndsAt
	}
	isActive := existing.IsActive
	if in.IsActive != nil {
		isActive = *in.IsActive
	}
	fs, err := s.Store.UpsertFlashSale(r.Context(), id, name, starts, ends, isActive, in.Items)
	if err != nil {
		writeError(w, err)
		return
	}
	s.audit(r, "flash_sale.update", "flash_sale", fmt.Sprint(id), "", map[string]any{"name": fs.Name, "is_active": fs.IsActive})
	writeData(w, http.StatusOK, fs)
}

func (s *Server) adminDeleteFlashSale(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	sales, _ := s.Store.ListFlashSales(r.Context())
	for i := range sales {
		if sales[i].ID == id {
			fs, err := s.Store.UpsertFlashSale(r.Context(), id, sales[i].Name, sales[i].StartsAt, sales[i].EndsAt, false, nil)
			if err != nil {
				writeError(w, err)
				return
			}
			s.audit(r, "flash_sale.deactivate", "flash_sale", fmt.Sprint(id), "", nil)
			writeData(w, http.StatusOK, fs)
			return
		}
	}
	writeError(w, platform.NotFound("Không tìm thấy flash sale"))
}

// ---- Reviews / users / audit / reports ----

func (s *Server) adminListReviews(w http.ResponseWriter, r *http.Request) {
	page, size, _ := platform.Pagination(r.URL.Query().Get("page"), r.URL.Query().Get("page_size"))
	reviews, total, err := s.Store.AdminListReviews(r.Context(), r.URL.Query().Get("status"), page, size)
	if err != nil {
		writeError(w, err)
		return
	}
	writeList(w, reviews, total, page, size)
}

func (s *Server) adminModerateReview(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var in struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	switch in.Status {
	case "approved", "hidden", "pending":
	default:
		writeError(w, platform.BadRequest("Trạng thái review không hợp lệ"))
		return
	}
	review, err := s.Store.ModerateReview(r.Context(), id, in.Status, in.Reason)
	if err != nil {
		writeError(w, err)
		return
	}
	s.audit(r, "review.moderate", "review", fmt.Sprint(id), in.Reason, map[string]any{"status": in.Status})
	writeData(w, http.StatusOK, review)
}

func (s *Server) adminListUsers(w http.ResponseWriter, r *http.Request) {
	page, size, _ := platform.Pagination(r.URL.Query().Get("page"), r.URL.Query().Get("page_size"))
	users, total, err := s.Store.ListUsers(r.Context(), r.URL.Query().Get("q"), page, size)
	if err != nil {
		writeError(w, err)
		return
	}
	writeList(w, users, total, page, size)
}

func (s *Server) adminSetRoles(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var in struct {
		Roles []string `json:"roles"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	for _, role := range in.Roles {
		if !auth.ValidRole(role) {
			writeError(w, platform.BadRequest("Vai trò không hợp lệ: "+role))
			return
		}
	}
	u, err := s.Store.SetUserRoles(r.Context(), id, in.Roles)
	if err != nil {
		writeError(w, err)
		return
	}
	s.audit(r, "user.roles", "user", fmt.Sprint(id), "", map[string]any{"roles": in.Roles})
	writeData(w, http.StatusOK, u)
}

func (s *Server) adminAuditLogs(w http.ResponseWriter, r *http.Request) {
	page, size, _ := platform.Pagination(r.URL.Query().Get("page"), r.URL.Query().Get("page_size"))
	logs, total, err := s.Store.AuditLogs(r.Context(), page, size)
	if err != nil {
		writeError(w, err)
		return
	}
	writeList(w, logs, total, page, size)
}

func (s *Server) adminInventoryLogs(w http.ResponseWriter, r *http.Request) {
	page, size, _ := platform.Pagination(r.URL.Query().Get("page"), r.URL.Query().Get("page_size"))
	logs, total, err := s.Store.InventoryLogs(r.Context(), page, size)
	if err != nil {
		writeError(w, err)
		return
	}
	writeList(w, logs, total, page, size)
}

func (s *Server) adminReports(w http.ResponseWriter, r *http.Request) {
	report, err := s.Store.ReportsSummary(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	resp := map[string]any{"data": report}
	for k, v := range report {
		resp[k] = v
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) adminOrdersCSV(w http.ResponseWriter, r *http.Request) {
	orders, err := s.Store.OrdersForCSV(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	s.audit(r, "report.export_csv", "orders", "", "", map[string]any{"rows": len(orders)})
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=orders.csv")
	_, _ = w.Write([]byte("\xef\xbb\xbf")) // BOM for Excel
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"code", "created_at", "customer_name", "customer_phone", "customer_email",
		"status", "payment_method", "payment_status", "subtotal", "flash_discount", "voucher_code",
		"voucher_discount", "shipping_fee", "shipping_discount", "total"})
	for _, o := range orders {
		_ = cw.Write([]string{o.Code, o.CreatedAt.Format(time.RFC3339), o.CustomerName, o.CustomerPhone, o.CustomerEmail,
			o.Status, o.PaymentMethod, o.PaymentStatus, fmt.Sprint(o.Subtotal), fmt.Sprint(o.FlashDiscount),
			o.VoucherCode, fmt.Sprint(o.VoucherDiscount), fmt.Sprint(o.ShippingFee), fmt.Sprint(o.ShippingDiscount),
			fmt.Sprint(o.Total)})
	}
	cw.Flush()
}

func (s *Server) adminSearchTerms(w http.ResponseWriter, r *http.Request) {
	page, size, _ := platform.Pagination(r.URL.Query().Get("page"), r.URL.Query().Get("page_size"))
	onlyZero := r.URL.Query().Get("zero_results") == "1" || r.URL.Query().Get("zero_results") == "true"
	terms, total, err := s.Store.SearchTerms(r.Context(), onlyZero, page, size)
	if err != nil {
		writeError(w, err)
		return
	}
	writeList(w, terms, total, page, size)
}
