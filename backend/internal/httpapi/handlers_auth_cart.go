package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"gearforge/backend/internal/auth"
	"gearforge/backend/internal/platform"
	"gearforge/backend/internal/promotions"
	"gearforge/backend/internal/store"

	"github.com/go-chi/chi/v5"
)

type authRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
}

func (s *Server) issueAuth(w http.ResponseWriter, r *http.Request, u store.User, status int) {
	// Merge guest cart into member cart on login/register.
	if token := r.Header.Get("X-Cart-Token"); token != "" {
		_ = s.Store.MergeGuestCartIntoUser(r.Context(), u.ID, token)
	}
	token, err := auth.IssueToken(s.Cfg.JWTSecret, u.ID, u.Email, u.Roles)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, status, map[string]any{
		"data":  map[string]any{"token": token, "user": u},
		"token": token, "access_token": token, "user": u,
	})
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var in authRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))
	if !strings.Contains(in.Email, "@") || len(in.Password) < 6 {
		writeError(w, platform.BadRequest("Email không hợp lệ hoặc mật khẩu dưới 6 ký tự"))
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	u, err := s.Store.CreateUser(r.Context(), in.Email, hash, in.Name, in.Phone, []string{auth.RoleCustomer})
	if err != nil {
		writeError(w, err)
		return
	}
	s.issueAuth(w, r, u, http.StatusCreated)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in authRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	key := loginKey(r, in.Email)
	if wait := s.limiter().retryAfter(key); wait > 0 {
		secs := int(wait.Seconds()) + 1
		w.Header().Set("Retry-After", strconv.Itoa(secs))
		writeError(w, platform.Err(http.StatusTooManyRequests, "too_many_attempts",
			"Đăng nhập sai quá nhiều lần, vui lòng thử lại sau ít phút"))
		return
	}
	u, err := s.Store.GetUserByEmail(r.Context(), strings.TrimSpace(in.Email))
	if err != nil || !u.IsActive || !auth.CheckPassword(u.PasswordHash, in.Password) {
		s.limiter().recordFailure(key)
		writeError(w, platform.Err(http.StatusUnauthorized, "invalid_credentials", "Email hoặc mật khẩu không đúng"))
		return
	}
	s.limiter().reset(key)
	s.issueAuth(w, r, u, http.StatusOK)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	u, err := s.Store.GetUserByID(r.Context(), c.UserID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, u)
}

// ---- Cart ----

func (s *Server) resolveCart(w http.ResponseWriter, r *http.Request) (store.Cart, error) {
	var userID int64
	if c := claimsFrom(r); c != nil {
		userID = c.UserID
	}
	cart, err := s.Store.GetOrCreateCart(r.Context(), userID, r.Header.Get("X-Cart-Token"))
	if err != nil {
		return cart, err
	}
	if cart.Token != "" {
		w.Header().Set("X-Cart-Token", cart.Token)
	}
	return cart, nil
}

func cartResponse(s *Server, r *http.Request, cart store.Cart) map[string]any {
	resp := map[string]any{
		"data": cart, "cart": cart, "items": cart.Items, "cart_token": cart.Token,
		"subtotal": cart.Subtotal, "shipping_fee": cart.ShippingFee, "total": cart.Total,
		"item_count": cart.ItemCount,
	}
	// Best voucher suggestion for the current cart.
	if len(cart.Items) > 0 {
		items := map[int64]int{}
		for _, it := range cart.Items {
			items[it.VariantID] += it.Quantity
		}
		if totals, err := s.Store.PriceCart(r.Context(), items); err == nil {
			if vouchers, err := s.Store.ListVouchers(r.Context(), true); err == nil {
				promos := []promotions.Voucher{}
				byID := map[int64]store.Voucher{}
				for _, v := range vouchers {
					promos = append(promos, v.ToPromo())
					byID[v.ID] = v
				}
				if best, res, ok := promotions.BestVoucher(promos, totals, time.Now()); ok {
					resp["best_voucher"] = map[string]any{
						"code": best.Code, "description": byID[best.ID].Description,
						"discount": res.Discount, "shipping_discount": res.ShippingDiscount,
						"total_discount": res.TotalDiscount(),
					}
				}
			}
		}
	}
	return resp
}

func (s *Server) getCart(w http.ResponseWriter, r *http.Request) {
	cart, err := s.resolveCart(w, r)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cartResponse(s, r, cart))
}

type cartItemRequest struct {
	VariantID int64 `json:"variant_id"`
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

func (s *Server) addCartItem(w http.ResponseWriter, r *http.Request) {
	var in cartItemRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	cart, err := s.resolveCart(w, r)
	if err != nil {
		writeError(w, err)
		return
	}
	variantID := in.VariantID
	if variantID == 0 && in.ProductID > 0 {
		p, err := s.Store.GetProductByID(r.Context(), in.ProductID)
		if err != nil || len(p.Variants) == 0 {
			writeError(w, platform.NotFound("Không tìm thấy sản phẩm"))
			return
		}
		variantID = p.Variants[0].ID
	}
	if variantID == 0 {
		writeError(w, platform.BadRequest("Thiếu variant_id"))
		return
	}
	if err := s.Store.AddCartItem(r.Context(), cart.ID, variantID, in.Quantity); err != nil {
		writeError(w, err)
		return
	}
	cart, err = s.Store.GetCart(r.Context(), cart.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	if cart.Token != "" {
		w.Header().Set("X-Cart-Token", cart.Token)
	}
	writeJSON(w, http.StatusOK, cartResponse(s, r, cart))
}

func (s *Server) setCartItem(w http.ResponseWriter, r *http.Request) {
	variantID, _ := strconv.ParseInt(chi.URLParam(r, "variant_id"), 10, 64)
	var in cartItemRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	cart, err := s.resolveCart(w, r)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := s.Store.SetCartItem(r.Context(), cart.ID, variantID, in.Quantity); err != nil {
		writeError(w, err)
		return
	}
	cart, err = s.Store.GetCart(r.Context(), cart.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	if cart.Token != "" {
		w.Header().Set("X-Cart-Token", cart.Token)
	}
	writeJSON(w, http.StatusOK, cartResponse(s, r, cart))
}

func (s *Server) removeCartItem(w http.ResponseWriter, r *http.Request) {
	variantID, _ := strconv.ParseInt(chi.URLParam(r, "variant_id"), 10, 64)
	cart, err := s.resolveCart(w, r)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := s.Store.RemoveCartItem(r.Context(), cart.ID, variantID); err != nil {
		writeError(w, err)
		return
	}
	cart, err = s.Store.GetCart(r.Context(), cart.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	if cart.Token != "" {
		w.Header().Set("X-Cart-Token", cart.Token)
	}
	writeJSON(w, http.StatusOK, cartResponse(s, r, cart))
}

// ---- Promotions ----

func (s *Server) currentFlashSale(w http.ResponseWriter, r *http.Request) {
	fs, err := s.Store.CurrentFlashSale(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	if fs == nil {
		writeJSON(w, http.StatusOK, map[string]any{"data": nil, "flash_sale": nil, "server_now": time.Now()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": fs, "flash_sale": fs, "server_now": fs.ServerNow,
		"id": fs.ID, "name": fs.Name, "starts_at": fs.StartsAt, "ends_at": fs.EndsAt, "items": fs.Items})
}

func (s *Server) availableVouchers(w http.ResponseWriter, r *http.Request) {
	vouchers, err := s.Store.ListVouchers(r.Context(), true)
	if err != nil {
		writeError(w, err)
		return
	}
	writeList(w, vouchers, len(vouchers), 1, len(vouchers))
}

type voucherValidateRequest struct {
	Code  string `json:"code"`
	Items []struct {
		VariantID int64 `json:"variant_id"`
		Quantity  int   `json:"quantity"`
	} `json:"items"`
}

// validateVoucher: with code -> evaluate it; without -> best voucher.
// Items optional: falls back to the caller's cart.
func (s *Server) validateVoucher(w http.ResponseWriter, r *http.Request) {
	var in voucherValidateRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	items := map[int64]int{}
	for _, it := range in.Items {
		items[it.VariantID] += it.Quantity
	}
	if len(items) == 0 {
		cart, err := s.resolveCart(w, r)
		if err != nil {
			writeError(w, err)
			return
		}
		for _, it := range cart.Items {
			items[it.VariantID] += it.Quantity
		}
	}
	if len(items) == 0 {
		writeError(w, platform.BadRequest("Giỏ hàng trống"))
		return
	}
	totals, err := s.Store.PriceCart(r.Context(), items)
	if err != nil {
		writeError(w, err)
		return
	}
	now := time.Now()
	if strings.TrimSpace(in.Code) != "" {
		v, err := s.Store.GetVoucherByCode(r.Context(), in.Code)
		if err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"valid": false, "code": in.Code,
				"reason": "Mã giảm giá không tồn tại", "message": "Mã giảm giá không tồn tại"})
			return
		}
		res := promotions.Evaluate(v.ToPromo(), totals, now)
		writeJSON(w, http.StatusOK, voucherEvalJSON(v, res, totals))
		return
	}
	vouchers, err := s.Store.ListVouchers(r.Context(), true)
	if err != nil {
		writeError(w, err)
		return
	}
	promos := []promotions.Voucher{}
	byID := map[int64]store.Voucher{}
	for _, v := range vouchers {
		promos = append(promos, v.ToPromo())
		byID[v.ID] = v
	}
	best, res, ok := promotions.BestVoucher(promos, totals, now)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"valid": false, "reason": "Chưa có mã nào áp dụng được cho giỏ này",
			"message": "Chưa có mã nào áp dụng được cho giỏ này", "totals": totalsJSON(totals)})
		return
	}
	writeJSON(w, http.StatusOK, voucherEvalJSON(byID[best.ID], res, totals))
}

func totalsJSON(t promotions.CartTotals) map[string]any {
	return map[string]any{"non_flash_total": t.NonFlashTotal, "flash_total": t.FlashTotal,
		"merchandise_total": t.MerchandiseTotal(), "shipping_fee": t.ShippingFee}
}

func voucherEvalJSON(v store.Voucher, res promotions.Result, totals promotions.CartTotals) map[string]any {
	return map[string]any{
		"valid": res.Valid, "code": v.Code, "description": v.Description, "type": v.Type,
		"discount": res.Discount, "shipping_discount": res.ShippingDiscount,
		"total_discount": res.TotalDiscount(), "reason": res.Reason, "message": res.Reason,
		"voucher": v, "totals": totalsJSON(totals),
	}
}

// ---- Wishlist ----

func (s *Server) getWishlist(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	products, err := s.Store.Wishlist(r.Context(), c.UserID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeList(w, products, len(products), 1, len(products))
}

func (s *Server) addWishlist(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	productID, _ := strconv.ParseInt(chi.URLParam(r, "product_id"), 10, 64)
	if err := s.Store.AddWishlist(r.Context(), c.UserID, productID); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"product_id": productID, "wishlisted": true}})
}

func (s *Server) removeWishlist(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	productID, _ := strconv.ParseInt(chi.URLParam(r, "product_id"), 10, 64)
	if err := s.Store.RemoveWishlist(r.Context(), c.UserID, productID); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"product_id": productID, "wishlisted": false}})
}
