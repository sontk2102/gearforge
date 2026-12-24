// Package httpapi: chi router, middleware and thin handlers.
// Business rules live in domain packages; SQL/transactions in store.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"gearforge/backend/internal/admin"
	"gearforge/backend/internal/auth"
	"gearforge/backend/internal/config"
	"gearforge/backend/internal/platform"
	"gearforge/backend/internal/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	Store *store.Store
	Cfg   config.Config
	Log   *slog.Logger

	limiterOnce  sync.Once
	loginLimiter *loginLimiter
}

type ctxKey string

const claimsKey ctxKey = "claims"

func claimsFrom(r *http.Request) *auth.Claims {
	c, _ := r.Context().Value(claimsKey).(*auth.Claims)
	return c
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(s.cors)
	r.Use(s.optionalAuth)

	r.Get("/health", s.health)
	r.Get("/health/db", s.healthDB)
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", s.health)
		r.Get("/health/db", s.healthDB)

		r.Post("/auth/register", s.register)
		r.Post("/auth/login", s.login)
		r.With(s.requireAuth).Get("/auth/me", s.me)

		r.Get("/categories", s.listCategories)
		r.Get("/products", s.listProducts)
		r.Get("/products/{slug}", s.getProduct)
		r.Get("/products/{slug}/reviews", s.productReviews)
		r.Get("/search/suggest", s.suggest)
		r.Get("/compare", s.compare)
		r.Post("/setup-builder/recommend", s.setupRecommend)

		r.Get("/cart", s.getCart)
		r.Get("/cart/items", s.getCart)
		r.Post("/cart/items", s.addCartItem)
		r.Patch("/cart/items/{variant_id}", s.setCartItem)
		r.Delete("/cart/items/{variant_id}", s.removeCartItem)

		r.Get("/flash-sales/current", s.currentFlashSale)
		r.Post("/vouchers/validate", s.validateVoucher)
		r.Get("/vouchers/available", s.availableVouchers)
		r.Get("/vouchers", s.availableVouchers)

		r.Post("/checkout", s.checkout)
		r.With(s.requireAuth).Get("/orders", s.myOrders)
		r.Post("/orders/lookup", s.lookupOrder)
		r.Get("/orders/{code}", s.getOrder)
		r.Post("/orders/{code}/cancel", s.cancelOrder)

		r.With(s.requireAuth).Get("/wishlist", s.getWishlist)
		r.With(s.requireAuth).Post("/wishlist/{product_id}", s.addWishlist)
		r.With(s.requireAuth).Delete("/wishlist/{product_id}", s.removeWishlist)

		r.With(s.requireAuth).Post("/reviews", s.createReview)

		r.Route("/admin", func(r chi.Router) {
			r.Use(s.requireAdmin)
			r.With(s.requirePerm(admin.PermDashboard)).Get("/dashboard", s.adminDashboard)
			r.Get("/products", s.adminListProducts)
			r.With(s.requirePerm(admin.PermProductsWrite)).Post("/products", s.adminCreateProduct)
			r.With(s.requirePerm(admin.PermProductsWrite)).Patch("/products/{id}", s.adminUpdateProduct)
			r.With(s.requirePerm(admin.PermProductsWrite)).Delete("/products/{id}", s.adminHideProduct)
			r.Patch("/variants/{id}", s.adminUpdateVariant) // price/stock checked inside
			r.With(s.requirePerm(admin.PermOrdersRead)).Get("/orders", s.adminListOrders)
			r.With(s.requirePerm(admin.PermOrdersRead)).Get("/orders/{code}", s.adminGetOrder)
			r.With(s.requirePerm(admin.PermOrdersWrite)).Patch("/orders/{code}/status", s.adminOrderStatus)
			r.With(s.requirePerm(admin.PermPromotionsWrite)).Get("/vouchers", s.adminListVouchers)
			r.With(s.requirePerm(admin.PermPromotionsWrite)).Post("/vouchers", s.adminCreateVoucher)
			r.With(s.requirePerm(admin.PermPromotionsWrite)).Patch("/vouchers/{id}", s.adminUpdateVoucher)
			r.With(s.requirePerm(admin.PermPromotionsWrite)).Delete("/vouchers/{id}", s.adminDeleteVoucher)
			r.With(s.requirePerm(admin.PermPromotionsWrite)).Get("/flash-sales", s.adminListFlashSales)
			r.With(s.requirePerm(admin.PermPromotionsWrite)).Post("/flash-sales", s.adminCreateFlashSale)
			r.With(s.requirePerm(admin.PermPromotionsWrite)).Patch("/flash-sales/{id}", s.adminUpdateFlashSale)
			r.With(s.requirePerm(admin.PermPromotionsWrite)).Delete("/flash-sales/{id}", s.adminDeleteFlashSale)
			r.Get("/reviews", s.adminListReviews)
			r.With(s.requirePerm(admin.PermReviewsWrite)).Patch("/reviews/{id}", s.adminModerateReview)
			r.With(s.requirePerm(admin.PermUsersWrite)).Get("/users", s.adminListUsers)
			r.With(s.requirePerm(admin.PermUsersWrite)).Patch("/users/{id}/roles", s.adminSetRoles)
			r.With(s.requirePerm(admin.PermAuditRead)).Get("/audit-logs", s.adminAuditLogs)
			r.Get("/inventory-logs", s.adminInventoryLogs)
			r.With(s.requirePerm(admin.PermReportsRead)).Get("/reports/summary", s.adminReports)
			r.With(s.requirePerm(admin.PermExportCSV)).Get("/reports/orders.csv", s.adminOrdersCSV)
			r.With(s.requirePerm(admin.PermSearchTerms)).Get("/search-terms", s.adminSearchTerms)
		})
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, platform.NotFound("Không tìm thấy đường dẫn"))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, platform.Err(http.StatusMethodNotAllowed, "method_not_allowed", "Phương thức không được hỗ trợ"))
	})
	return r
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "gearforge-backend", "time": time.Now()})
}

func (s *Server) healthDB(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := s.Store.Pool.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "error", "db": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "db": "ok", "time": time.Now()})
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && s.originAllowed(origin, r.Host) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PATCH,PUT,DELETE,OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization,Content-Type,Idempotency-Key,X-Cart-Token")
			w.Header().Set("Access-Control-Expose-Headers", "X-Cart-Token,Content-Disposition")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) originAllowed(origin, host string) bool {
	for _, o := range s.Cfg.CORSOrigins {
		if o == "*" || o == origin {
			return true
		}
	}
	// Same origin always allowed.
	if u, err := url.Parse(origin); err == nil && u.Host == host {
		return true
	}
	return false
}

func (s *Server) optionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if strings.HasPrefix(h, "Bearer ") {
			if claims, err := auth.ParseToken(s.Cfg.JWTSecret, strings.TrimSpace(h[7:])); err == nil {
				r = r.WithContext(context.WithValue(r.Context(), claimsKey, claims))
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if claimsFrom(r) == nil {
			writeError(w, platform.Unauthorized(""))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := claimsFrom(r)
		if c == nil {
			writeError(w, platform.Unauthorized(""))
			return
		}
		// Roles are re-read from DB so role changes apply immediately.
		roles, err := s.Store.UserRoles(r.Context(), c.UserID)
		if err != nil || !auth.IsAdmin(roles) {
			writeError(w, platform.Forbidden("Khu vực quản trị yêu cầu tài khoản admin"))
			return
		}
		c.Roles = roles
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requirePerm(perm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := claimsFrom(r)
			if c == nil || !admin.Can(c.Roles, perm) {
				writeError(w, platform.Forbidden(""))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
