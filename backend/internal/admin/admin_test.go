package admin

import (
	"testing"

	"gearforge/backend/internal/auth"
)

func TestRBACMatrix(t *testing.T) {
	// Warehouse: stock yes, price no.
	if !Can([]string{auth.RoleWarehouse}, PermStockWrite) {
		t.Error("warehouse should write stock")
	}
	if Can([]string{auth.RoleWarehouse}, PermPriceWrite) {
		t.Error("warehouse must NOT write price")
	}
	// Marketing: promotions yes, CSV export no.
	if !Can([]string{auth.RoleMarketing}, PermPromotionsWrite) {
		t.Error("marketing should write promotions")
	}
	if Can([]string{auth.RoleMarketing}, PermExportCSV) {
		t.Error("marketing must NOT export customer CSV")
	}
	// Auditor: read-only.
	for _, perm := range []string{PermProductsWrite, PermPriceWrite, PermStockWrite, PermOrdersWrite, PermPromotionsWrite, PermReviewsWrite, PermUsersWrite} {
		if Can([]string{auth.RoleAuditor}, perm) {
			t.Errorf("auditor must not have write perm %s", perm)
		}
	}
	if !Can([]string{auth.RoleAuditor}, PermAuditRead) {
		t.Error("auditor should read audit logs")
	}
	// Super admin bypasses everything.
	for _, perm := range []string{PermPriceWrite, PermExportCSV, PermUsersWrite} {
		if !Can([]string{auth.RoleSuperAdmin}, perm) {
			t.Errorf("super_admin should bypass %s", perm)
		}
	}
	// Customer: nothing.
	if Can([]string{auth.RoleCustomer}, PermDashboard) {
		t.Error("customer must not access admin")
	}
}
