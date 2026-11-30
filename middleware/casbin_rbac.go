package middleware

import (
	"net/http"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/model/common/response"
	"github.com/mo7amed4522/tayara_api/service"
	"github.com/mo7amed4522/tayara_api/utils"
	"go.uber.org/zap"
)

var casbinService = service.ServiceGroupApp.SystemServiceGroup.CasbinService

// casbinEnforcer returns the process-wide enforcer. It is a variable so the
// conformance test can substitute an in-memory model instead of needing a live
// database; production always resolves the shared, synced instance.
var casbinEnforcer = func() *casbin.SyncedCachedEnforcer {
	return casbinService.Casbin()
}

// CasbinHandler enforces route-level RBAC on the admin group.
//
// The subject is the caller's role name (ceo / ops_admin / support / finance),
// resolved from the authority id that the guard-installed principal carries. The
// object is the request path exactly as it is registered and seeded, and the
// action is the HTTP method.
//
// Failures are distinguished on purpose: a policy "no" is a legitimate deny and
// returns 403; an enforcer error or a missing enforcer is a bug and returns 500
// with a logged error, never a silent allow and never a panic.
func CasbinHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Identity comes from the guard-installed principal (PH1-3): a request
		// that never passed a guard has authority 0 and is denied below.
		role, known := constants.RoleForAuthority(utils.GetPrincipalAuthorityID(c))
		if !known {
			c.AbortWithStatusJSON(http.StatusForbidden, response.Response{
				Code: response.ERROR,
				Data: gin.H{},
				Msg:  "Insufficient permissions",
			})
			return
		}

		obj := c.Request.URL.Path
		act := c.Request.Method

		e := casbinEnforcer()
		if e == nil {
			// N7: a failed adapter init leaves the enforcer nil (PH2-12 owns the
			// root cause). Fail closed with 500 instead of dereferencing it.
			global.GVA_LOG.Error("casbin enforcer unavailable; refusing request",
				zap.String("path", obj), zap.String("method", act), zap.String("role", role))
			c.AbortWithStatusJSON(http.StatusInternalServerError, response.Response{
				Code: response.ERROR,
				Data: gin.H{},
				Msg:  "casbin enforcer unavailable",
			})
			return
		}

		allowed, err := e.Enforce(role, obj, act)
		if err != nil {
			// An enforcement error is not a permission decision: log it and fail
			// closed with 500 so it pages instead of looking like a 403.
			global.GVA_LOG.Error("casbin enforce failed; refusing request",
				zap.Error(err), zap.String("path", obj), zap.String("method", act), zap.String("role", role))
			c.AbortWithStatusJSON(http.StatusInternalServerError, response.Response{
				Code: response.ERROR,
				Data: gin.H{},
				Msg:  "authorization engine error",
			})
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, response.Response{
				Code: response.ERROR,
				Data: gin.H{},
				Msg:  "Insufficient permissions",
			})
			return
		}
		c.Next()
	}
}
