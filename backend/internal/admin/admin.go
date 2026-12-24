// Package admin defines the RBAC permission matrix (SPEC 4.9).
// super_admin bypasses every check (see auth.HasRole).
package admin

import "gearforge/backend/internal/auth"

// Permission names used by httpapi guards.
const (
	PermDashboard       = "dashboard"
	PermProductsWrite   = "products_write"
	PermPriceWrite      = "price_write"
	PermStockWrite      = "stock_write"
	PermOrdersRead      = "orders_read"
	PermOrdersWrite     = "orders_write"
	PermPromotionsWrite = "promotions_write"
	PermReviewsWrite    = "reviews_write"
	PermUsersWrite      = "users_write"
	PermAuditRead       = "audit_read"
	PermReportsRead     = "reports_read"
	PermExportCSV       = "export_csv" // marketing must NOT have this
	PermSearchTerms     = "search_terms"
)

var matrix = map[string][]string{
	PermDashboard:       {auth.RoleCatalog, auth.RoleOrderOps, auth.RoleWarehouse, auth.RoleMarketing, auth.RoleAuditor},
	PermProductsWrite:   {auth.RoleCatalog},
	PermPriceWrite:      {auth.RoleCatalog}, // warehouse deliberately absent
	PermStockWrite:      {auth.RoleCatalog, auth.RoleWarehouse},
	PermOrdersRead:      {auth.RoleOrderOps, auth.RoleWarehouse, auth.RoleAuditor},
	PermOrdersWrite:     {auth.RoleOrderOps},
	PermPromotionsWrite: {auth.RoleMarketing},
	PermReviewsWrite:    {auth.RoleOrderOps, auth.RoleMarketing},
	PermUsersWrite:      {}, // super_admin only
	PermAuditRead:       {auth.RoleAuditor},
	PermReportsRead:     {auth.RoleOrderOps, auth.RoleMarketing, auth.RoleAuditor},
	PermExportCSV:       {auth.RoleOrderOps, auth.RoleAuditor}, // marketing excluded: customer data
	PermSearchTerms:     {auth.RoleCatalog, auth.RoleMarketing, auth.RoleAuditor},
}

// Can reports whether roles grant permission. Auditor is read-only:
// it only appears in read permissions above.
func Can(roles []string, perm string) bool {
	return auth.HasRole(roles, matrix[perm]...)
}
