package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"gearforge/backend/internal/auth"
	"gearforge/backend/internal/payments"
	"gearforge/backend/internal/platform"
	"gearforge/backend/internal/reviews"
	"gearforge/backend/internal/store"

	"github.com/go-chi/chi/v5"
)

type checkoutRequest struct {
	Items []struct {
		VariantID int64 `json:"variant_id"`
		Quantity  int   `json:"quantity"`
	} `json:"items"`
	VoucherCode string `json:"voucher_code"`
	Customer    *struct {
		Name    string `json:"name"`
		Phone   string `json:"phone"`
		Email   string `json:"email"`
		Address string `json:"address"`
	} `json:"customer"`
	Name            string          `json:"name"`
	Phone           string          `json:"phone"`
	Email           string          `json:"email"`
	Address         json.RawMessage `json:"address"`
	ShippingAddress json.RawMessage `json:"shipping_address"`
	Note            string          `json:"note"`
	PaymentMethod   string          `json:"payment_method"`
	SimulateFailure bool            `json:"simulate_payment_failure"`
}

func addressString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var m map[string]any
	if json.Unmarshal(raw, &m) == nil {
		parts := []string{}
		for _, k := range []string{"line", "street", "address", "ward", "district", "city", "province"} {
			if v, ok := m[k].(string); ok && v != "" {
				parts = append(parts, v)
			}
		}
		return strings.Join(parts, ", ")
	}
	return ""
}

func (s *Server) checkout(w http.ResponseWriter, r *http.Request) {
	idemKey := r.Header.Get("Idempotency-Key")
	if strings.TrimSpace(idemKey) == "" {
		writeError(w, platform.Err(400, "idempotency_key_required", "Thiếu header Idempotency-Key"))
		return
	}
	var in checkoutRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	name, phone, email := in.Name, in.Phone, in.Email
	address := addressString(in.ShippingAddress)
	if address == "" {
		address = addressString(in.Address)
	}
	if in.Customer != nil {
		if name == "" {
			name = in.Customer.Name
		}
		if phone == "" {
			phone = in.Customer.Phone
		}
		if email == "" {
			email = in.Customer.Email
		}
		if address == "" {
			address = in.Customer.Address
		}
	}
	if strings.TrimSpace(name) == "" || strings.TrimSpace(phone) == "" || strings.TrimSpace(address) == "" {
		writeError(w, platform.BadRequest("Thiếu họ tên, số điện thoại hoặc địa chỉ giao hàng"))
		return
	}
	if !payments.ValidMethod(in.PaymentMethod) {
		writeError(w, platform.BadRequest("Phương thức thanh toán không hợp lệ (cod, vietqr, ewallet — giả lập)"))
		return
	}
	items := map[int64]int{}
	for _, it := range in.Items {
		if it.VariantID > 0 && it.Quantity > 0 {
			items[it.VariantID] += it.Quantity
		}
	}
	var cartID int64
	if len(items) == 0 {
		cart, err := s.resolveCart(w, r)
		if err != nil {
			writeError(w, err)
			return
		}
		cartID = cart.ID
		for _, it := range cart.Items {
			items[it.VariantID] += it.Quantity
		}
	} else {
		// Still clear the caller's cart after a successful explicit checkout.
		if cart, err := s.resolveCart(w, r); err == nil {
			cartID = cart.ID
		}
	}
	// Empty items may still be an idempotent replay; PlaceOrder decides.
	var userID *int64
	if c := claimsFrom(r); c != nil {
		userID = &c.UserID
	}
	order, existed, err := s.Store.PlaceOrder(r.Context(), store.PlaceOrderInput{
		UserID: userID, Items: items, VoucherCode: in.VoucherCode,
		CustomerName: name, CustomerPhone: phone, CustomerEmail: email,
		ShippingAddress: address, Note: in.Note, PaymentMethod: in.PaymentMethod,
		SimulateFailure: in.SimulateFailure, IdempotencyKey: idemKey, CartID: cartID,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	status := http.StatusCreated
	if existed {
		status = http.StatusOK
	}
	writeJSON(w, status, map[string]any{
		"data": order, "order": order, "code": order.Code, "status": order.Status,
		"total": order.Total, "payment_note": payments.SimulatedNote, "idempotent_replay": existed,
	})
}

func (s *Server) myOrders(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	page, size, _ := platform.Pagination(r.URL.Query().Get("page"), r.URL.Query().Get("page_size"))
	orders, total, err := s.Store.ListUserOrders(r.Context(), c.UserID, page, size)
	if err != nil {
		writeError(w, err)
		return
	}
	writeList(w, orders, total, page, size)
}

// getOrder: owner or admin; other people's orders are 404.
func (s *Server) getOrder(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	order, err := s.Store.GetOrderByCode(r.Context(), code, false)
	if err != nil {
		writeError(w, err)
		return
	}
	c := claimsFrom(r)
	if c == nil {
		writeError(w, platform.NotFound("Không tìm thấy đơn hàng"))
		return
	}
	roles, _ := s.Store.UserRoles(r.Context(), c.UserID)
	if auth.IsAdmin(roles) {
		writeData(w, http.StatusOK, order)
		return
	}
	if order.UserID == nil || *order.UserID != c.UserID {
		writeError(w, platform.NotFound("Không tìm thấy đơn hàng"))
		return
	}
	writeData(w, http.StatusOK, order)
}

func (s *Server) lookupOrder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code  string `json:"code"`
		Phone string `json:"phone"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	if in.Code == "" || in.Phone == "" {
		writeError(w, platform.BadRequest("Thiếu mã đơn hoặc số điện thoại"))
		return
	}
	order, err := s.Store.LookupOrder(r.Context(), in.Code, in.Phone)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, order)
}

func (s *Server) cancelOrder(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	var in struct {
		Phone  string `json:"phone"`
		Reason string `json:"reason"`
	}
	_ = decodeJSON(r, &in) // body optional
	order, err := s.Store.GetOrderByCode(r.Context(), code, false)
	if err != nil {
		writeError(w, err)
		return
	}
	// Authorize: owner, admin, or guest proving phone.
	c := claimsFrom(r)
	authorized := false
	actor := "customer"
	if c != nil {
		roles, _ := s.Store.UserRoles(r.Context(), c.UserID)
		if auth.IsAdmin(roles) {
			authorized = true
			actor = c.Email
		} else if order.UserID != nil && *order.UserID == c.UserID {
			authorized = true
			actor = c.Email
		}
	}
	if !authorized && in.Phone != "" {
		if _, err := s.Store.LookupOrder(r.Context(), code, in.Phone); err == nil {
			authorized = true
			actor = "guest"
		}
	}
	if !authorized {
		writeError(w, platform.NotFound("Không tìm thấy đơn hàng"))
		return
	}
	reason := in.Reason
	if reason == "" {
		reason = "Khách hủy đơn"
	}
	cancelled, err := s.Store.CancelOrder(r.Context(), code, actor, reason)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, cancelled)
}

// ---- Reviews ----

func (s *Server) productReviews(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if _, err := s.Store.GetProductBySlug(r.Context(), slug, false); err != nil {
		writeError(w, err)
		return
	}
	reviewsList, avg, count, err := s.Store.ProductReviews(r.Context(), slug)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data": reviewsList, "items": reviewsList, "reviews": reviewsList,
		"total": count, "average_rating": avg, "rating": avg, "review_count": count,
	})
}

func (s *Server) createReview(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	var in struct {
		ProductID   int64  `json:"product_id"`
		ProductSlug string `json:"product_slug"`
		OrderID     int64  `json:"order_id"`
		OrderCode   string `json:"order_code"`
		Rating      int    `json:"rating"`
		Title       string `json:"title"`
		Body        string `json:"body"`
		Comment     string `json:"comment"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	body := in.Body
	if body == "" {
		body = in.Comment
	}
	if !reviews.ValidRating(in.Rating) || !reviews.ValidBody(body) {
		writeError(w, platform.BadRequest("Điểm đánh giá 1-5 và nội dung tối thiểu 3 ký tự"))
		return
	}
	productID := in.ProductID
	if productID == 0 && in.ProductSlug != "" {
		p, err := s.Store.GetProductBySlug(r.Context(), in.ProductSlug, false)
		if err != nil {
			writeError(w, err)
			return
		}
		productID = p.ID
	}
	if productID == 0 || (in.OrderID == 0 && in.OrderCode == "") {
		writeError(w, platform.BadRequest("Thiếu product_id hoặc order_code"))
		return
	}
	review, err := s.Store.CreateReview(r.Context(), c.UserID, productID, in.OrderCode, in.OrderID, in.Rating, in.Title, body)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"data": review, "review": review,
		"message": "Đánh giá đã gửi, chờ duyệt trước khi hiển thị",
	})
}
