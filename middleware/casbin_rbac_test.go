package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/gin-gonic/gin"
	"github.com/mo7amed4522/tayara_api/config"
	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/source/rbac"
	"github.com/mo7amed4522/tayara_api/utils"
	local_cache "github.com/songzhibin97/gkit/cache/local_cache"
	"go.uber.org/zap"
)

// T-PH1-4: a support admin is refused (403) on a ceo-only admin route, the ceo
// admin is allowed (200) on the same route, and support is allowed on a route
// classified for support. The policy matrix and the model are the ones the
// production seed and enforcer use, so this exercises the real rules.
func Test_T_PH1_4_AdminRoleMatrix(t *testing.T) {
	gin.SetMode(gin.TestMode)
	global.GVA_LOG = zap.NewNop()
	global.BlackCache = local_cache.NewCache()
	global.GVA_CONFIG.JWT = config.JWT{
		SigningKey:         strings.Repeat("A", 48),
		CustomerSigningKey: strings.Repeat("B", 48),
		AgentSigningKey:    strings.Repeat("C", 48),
		ExpiresTime:        "7d",
		BufferTime:         "5h",
		Issuer:             "tayara-api",
	}

	m, err := model.NewModelFromString(constants.CasbinModelText)
	if err != nil {
		t.Fatalf("model: %v", err)
	}
	enforcer, err := casbin.NewSyncedCachedEnforcer(m)
	if err != nil {
		t.Fatalf("enforcer: %v", err)
	}
	for _, p := range rbac.Rows() {
		if _, err := enforcer.AddPolicy(p.Role, p.Path, p.Method); err != nil {
			t.Fatalf("AddPolicy %s %s %s: %v", p.Role, p.Path, p.Method, err)
		}
	}

	// Substitute the enforcer: no database is required to prove the mount.
	prev := casbinEnforcer
	casbinEnforcer = func() *casbin.SyncedCachedEnforcer { return enforcer }
	t.Cleanup(func() { casbinEnforcer = prev })

	ok := func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) }

	r := gin.New()
	r.GET("/api/v1/system/casbin/policies", SystemJWTAuth(), CasbinHandler(), ok)
	r.GET("/api/v1/support/admin/tickets", SystemJWTAuth(), CasbinHandler(), ok)
	r.GET("/api/v1/payment/payouts", SystemJWTAuth(), CasbinHandler(), ok)

	mint := func(authorityID uint) string {
		tok, _, err := utils.LoginTokenWithAuthority(fakeAdmin{id: 7, name: "admin7"}, authorityID)
		if err != nil {
			t.Fatalf("mint authority %d: %v", authorityID, err)
		}
		return tok
	}
	ceo := mint(constants.AuthoritySystem)
	ops := mint(constants.AuthorityOpsAdmin)
	support := mint(constants.AuthoritySupport)
	finance := mint(constants.AuthorityFinance)

	do := func(path, token string) int {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if token != "" {
			// All four roles are admin tokens, so they travel on the S-token header.
			req.Header.Set(SystemTokenHeader, token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}

	const ceoOnly = "/api/v1/system/casbin/policies"
	const supportRoute = "/api/v1/support/admin/tickets"
	const financeRoute = "/api/v1/payment/payouts"

	if got := do(ceoOnly, support); got != http.StatusForbidden {
		t.Fatalf("support on ceo-only route: got %d, want 403", got)
	}
	if got := do(ceoOnly, ceo); got != http.StatusOK {
		t.Fatalf("ceo on ceo-only route: got %d, want 200", got)
	}
	if got := do(supportRoute, support); got != http.StatusOK {
		t.Fatalf("support on support route: got %d, want 200", got)
	}
	if got := do(financeRoute, finance); got != http.StatusOK {
		t.Fatalf("finance on finance route: got %d, want 200", got)
	}
	if got := do(financeRoute, support); got != http.StatusForbidden {
		t.Fatalf("support on finance-only route: got %d, want 403", got)
	}
	if got := do(ceoOnly, ops); got != http.StatusForbidden {
		t.Fatalf("ops_admin on ceo-only route: got %d, want 403", got)
	}
	if got := do(ceoOnly, ""); got != http.StatusUnauthorized {
		t.Fatalf("no token on guarded route: got %d, want 401", got)
	}
}

// fakeAdmin satisfies system.Login without touching the database.
type fakeAdmin struct {
	id   uint
	name string
}

func (f fakeAdmin) GetUserId() uint     { return f.id }
func (f fakeAdmin) GetUsername() string { return f.name }
func (f fakeAdmin) GetNickname() string { return f.name }
func (f fakeAdmin) GetUserInfo() any    { return nil }
