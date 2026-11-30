// Package rbac owns the four-role route matrix that CasbinHandler enforces on
// the admin (systemPrivate) guard group. It is pure data: it is imported by the
// database seed in source/system and by the conformance test, so the tested
// matrix is the seeded matrix.
package rbac

import "github.com/mo7amed4522/tayara_api/constants"

// Policy is one casbin_rule row: p, Role, Path, Method.
type Policy struct {
	Role   string
	Path   string
	Method string
}

// adminRoute is one route mounted on systemPrivate. Roles lists every role that
// may reach it in addition to ceo: ceo is granted every admin route by
// construction (see Rows), which also guarantees no seeded route is locked out.
type adminRoute struct {
	Path   string
	Method string
	Roles  []string
}

// adminRoutes is the authoritative classification of initialize/router_biz.go's
// systemPrivate surface. Every route registered on that group must appear here.
var adminRoutes = []adminRoute{
	// ── system admin auth & profile ────────────────────────────────────────
	{"/api/v1/system/changePassword", "POST", []string{constants.RoleOpsAdmin, constants.RoleSupport, constants.RoleFinance}},
	{"/api/v1/system/jobs", "GET", nil},
	// ── casbin policy management (system itself) ───────────────────────────
	{"/api/v1/system/casbin/policies", "GET", nil},
	{"/api/v1/system/casbin/policies", "PUT", nil},
	{"/api/v1/system/casbin/policy", "PUT", nil},
	// ── agent lifecycle (admin side) ───────────────────────────────────────
	{"/api/v1/agent/admin", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/agent/admin/detail", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/agent/admin/approve", "POST", []string{constants.RoleOpsAdmin}},
	{"/api/v1/agent/admin/reject", "POST", []string{constants.RoleOpsAdmin}},
	{"/api/v1/agent/admin/suspend", "POST", []string{constants.RoleOpsAdmin}},
	{"/api/v1/agent/admin/note", "POST", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	// ── user lifecycle (admin side) ────────────────────────────────────────
	{"/api/v1/user/admin", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/user/admin/block", "POST", []string{constants.RoleOpsAdmin}},
	// ── catalog moderation ─────────────────────────────────────────────────
	{"/api/v1/catalog/admin/packages", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/catalog/admin/packages/detail", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/catalog/admin/packages/status", "PUT", []string{constants.RoleOpsAdmin}},
	// ── booking administration ─────────────────────────────────────────────
	{"/api/v1/booking/admin", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/booking/admin/force-cancel", "POST", []string{constants.RoleOpsAdmin}},
	{"/api/v1/booking/admin/kyc", "POST", []string{constants.RoleOpsAdmin}},
	{"/api/v1/booking/admin/disputes", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/booking/admin/disputes/resolve", "POST", []string{constants.RoleOpsAdmin}},
	{"/api/v1/booking/admin/documents/audit", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	// ── payment: finance only ──────────────────────────────────────────────
	{"/api/v1/payment/capture", "POST", []string{constants.RoleFinance}},
	{"/api/v1/payment/refund", "POST", []string{constants.RoleFinance}},
	{"/api/v1/payment/payouts/prepare", "POST", []string{constants.RoleFinance}},
	{"/api/v1/payment/payouts/pay", "POST", []string{constants.RoleFinance}},
	{"/api/v1/payment/payouts", "GET", []string{constants.RoleFinance}},
	{"/api/v1/payment/commission/override", "POST", []string{constants.RoleFinance}},
	{"/api/v1/payment/commission", "GET", []string{constants.RoleFinance}},
	// ── engage / content ───────────────────────────────────────────────────
	{"/api/v1/engage/admin/reviews", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/engage/admin/reviews/status", "PUT", []string{constants.RoleOpsAdmin}},
	{"/api/v1/engage/ads", "POST", []string{constants.RoleOpsAdmin}},
	{"/api/v1/engage/ads", "PUT", []string{constants.RoleOpsAdmin}},
	{"/api/v1/engage/ads/status", "PUT", []string{constants.RoleOpsAdmin}},
	{"/api/v1/engage/ads", "DELETE", []string{constants.RoleOpsAdmin}},
	{"/api/v1/engage/admin/ads", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/engage/admin/ads/analytics", "GET", []string{constants.RoleFinance}},
	{"/api/v1/engage/admin/notifications", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/engage/admin/notifications/resend", "POST", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/engage/admin/notification-templates", "POST", []string{constants.RoleOpsAdmin}},
	{"/api/v1/engage/admin/notification-templates", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/engage/admin/notification-templates", "DELETE", []string{constants.RoleOpsAdmin}},
	{"/api/v1/engage/admin/coupons", "POST", []string{constants.RoleFinance}},
	{"/api/v1/engage/admin/coupons", "GET", []string{constants.RoleFinance}},
	// ── analytics (financial) ──────────────────────────────────────────────
	{"/api/v1/analytics/admin/users", "GET", []string{constants.RoleFinance}},
	{"/api/v1/analytics/admin/agents", "GET", []string{constants.RoleFinance}},
	{"/api/v1/analytics/admin/business", "GET", []string{constants.RoleFinance}},
	// ── support staff inbox ────────────────────────────────────────────────
	{"/api/v1/support/admin/tickets", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/support/admin/tickets/:id", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/support/admin/tickets/:id/assign", "POST", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/support/admin/tickets/:id/assignments", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/support/admin/tickets/:id/review", "POST", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/support/admin/tickets/:id/reviews", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/support/admin/chat-settings", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/support/admin/chat-settings", "PUT", []string{constants.RoleOpsAdmin}},
	{"/api/v1/support/admin/faqs", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/support/admin/faqs", "POST", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/support/admin/faqs", "PUT", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/support/admin/faqs/status", "PUT", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	// ── base lookups & platform settings (system config) ───────────────────
	{"/api/v1/base/categories", "POST", []string{constants.RoleOpsAdmin}},
	{"/api/v1/base/categories", "DELETE", []string{constants.RoleOpsAdmin}},
	{"/api/v1/base/settings", "GET", nil},
	{"/api/v1/base/settings/keys", "GET", nil},
	{"/api/v1/base/settings/:key", "GET", nil},
	{"/api/v1/base/settings", "PUT", nil},
	{"/api/v1/base/settings/:key", "DELETE", nil},
	{"/api/v1/base/settings/reset", "POST", nil},
	{"/api/v1/base/settings/history", "POST", nil},
	{"/api/v1/base/settings/history", "GET", nil},
	// ── recommendation engine & content review ─────────────────────────────
	{"/api/v1/recommendation/createRecommendation", "POST", []string{constants.RoleOpsAdmin}},
	{"/api/v1/recommendation/updateRecommendation", "PUT", []string{constants.RoleOpsAdmin}},
	{"/api/v1/recommendation/deleteRecommendation", "DELETE", []string{constants.RoleOpsAdmin}},
	{"/api/v1/recommendation/deleteRecommendationByIds", "DELETE", []string{constants.RoleOpsAdmin}},
	{"/api/v1/recommendation/findRecommendation", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/recommendation/getRecommendationList", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/recommendation/review", "POST", []string{constants.RoleOpsAdmin}},
	{"/api/v1/recommendation/batchReview", "POST", []string{constants.RoleOpsAdmin}},
	{"/api/v1/recommendation/generate", "POST", []string{constants.RoleOpsAdmin}},
	{"/api/v1/recommendation/getRunList", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/recommendation/findRun", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/recommendation/getStats", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/recommendation/getSetting", "GET", nil},
	{"/api/v1/recommendation/updateSetting", "PUT", nil},
	// ── global search ──────────────────────────────────────────────────────
	{"/api/v1/admin/search", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	// ── CSV exports ────────────────────────────────────────────────────────
	{"/api/v1/admin/export/users", "GET", []string{constants.RoleOpsAdmin}},
	{"/api/v1/admin/export/agents", "GET", []string{constants.RoleOpsAdmin}},
	{"/api/v1/admin/export/bookings", "GET", []string{constants.RoleOpsAdmin}},
	{"/api/v1/admin/export/payments", "GET", []string{constants.RoleFinance}},
	// ── e-ticket ───────────────────────────────────────────────────────────
	{"/api/v1/admin/tickets/:id/pdf", "GET", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
	{"/api/v1/admin/tickets/:id/send", "POST", []string{constants.RoleOpsAdmin, constants.RoleSupport}},
}

// Routes exposes the classification (path, method, extra roles) for reporting
// and for the coverage test.
func Routes() []struct {
	Path   string
	Method string
	Roles  []string
} {
	out := make([]struct {
		Path   string
		Method string
		Roles  []string
	}, 0, len(adminRoutes))
	for _, r := range adminRoutes {
		out = append(out, struct {
			Path   string
			Method string
			Roles  []string
		}{r.Path, r.Method, r.Roles})
	}
	return out
}

// Rows expands the classification into casbin_rule rows. ceo is added to every
// route, so the returned slice is the complete, gap-free admin policy set.
func Rows() []Policy {
	out := make([]Policy, 0, len(adminRoutes)*2)
	for _, r := range adminRoutes {
		out = append(out, Policy{Role: constants.RoleCEO, Path: r.Path, Method: r.Method})
		for _, role := range r.Roles {
			out = append(out, Policy{Role: role, Path: r.Path, Method: r.Method})
		}
	}
	return out
}

// Roles returns the four role subjects, in documentation order.
func Roles() []string {
	return []string{constants.RoleCEO, constants.RoleOpsAdmin, constants.RoleSupport, constants.RoleFinance}
}
