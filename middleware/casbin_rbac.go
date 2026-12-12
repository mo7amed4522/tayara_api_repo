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

var casbinEnforcer = func() *casbin.SyncedCachedEnforcer {
	return casbinService.Casbin()
}

func CasbinHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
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
