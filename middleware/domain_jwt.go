package middleware

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/model/common/response"
	"github.com/mo7amed4522/tayara_api/utils"
)

const sessionRevokedMessage = "session expired, please log in again"

const (
	BxTokenHeader     = "X-token"
	ManageTokenHeader = "A-token"
	SystemTokenHeader = "S-token"
)

func BxDomainJWTAuth() gin.HandlerFunc {
	return domainJWTAuth(BxTokenHeader, "bxClaims", "bxUserID", utils.PrincipalCustomer, utils.NewCustomerJWT)
}

func ManageJWTAuth() gin.HandlerFunc {
	return domainJWTAuth(ManageTokenHeader, "manageClaims", "manageUserID", utils.PrincipalAgent, utils.NewAgentJWT)
}

func SystemJWTAuth() gin.HandlerFunc {
	return domainJWTAuth(SystemTokenHeader, "claims", "systemUserID", utils.PrincipalSystemAdmin, utils.NewJWT)
}

func SupportJWTAuth() gin.HandlerFunc {
	customer := BxDomainJWTAuth()
	staff := SystemJWTAuth()
	return func(c *gin.Context) {
		token := c.GetHeader(BxTokenHeader)
		if token == "" {
			token = c.GetHeader(strings.ToLower(BxTokenHeader))
		}
		if token != "" {
			customer(c)
			return
		}
		staff(c)
	}
}

func domainJWTAuth(headerName, claimsKey, userIDKey string, principalType utils.PrincipalType, parser func() *utils.JWT) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader(headerName)
		if token == "" {
			token = c.GetHeader(strings.ToLower(headerName))
		}
		if token == "" {
			cookieToken, err := c.Cookie(headerName)
			if err == nil && cookieToken != "" {
				token = cookieToken
			}
		}
		if token == "" {
			cookieToken, err := c.Cookie(strings.ToLower(headerName))
			if err == nil && cookieToken != "" {
				token = cookieToken
			}
		}
		if token == "" {
			response.NoAuth("Not logged in or illegal access", c)
			c.Abort()
			return
		}
		if jwtService.IsBlacklist(token) {
			response.NoAuth("Token has been invalidated. Please log in again.", c)
			c.Abort()
			return
		}
		j := parser()
		claims, err := j.ParseToken(token)
		if err != nil {
			if errors.Is(err, utils.TokenExpired) {
				response.NoAuth("Authorization has expired", c)
				c.Abort()
				return
			}
			response.NoAuth("Not logged in or illegal access", c)
			c.Abort()
			return
		}
		if revoked, rerr := jwtService.SessionRejected(principalType, claims.BaseClaims.ID, claims.SessionEpoch); rerr != nil || revoked {
			if rerr != nil && global.GVA_LOG != nil {
				global.GVA_LOG.Error("session revocation check failed", zap.Error(rerr))
			}
			response.NoAuth(sessionRevokedMessage, c)
			c.Abort()
			return
		}
		c.Set(claimsKey, claims)
		c.Set(userIDKey, claims.BaseClaims.ID)
		if principalType != utils.PrincipalNone {
			utils.SetPrincipal(c, utils.Principal{
				Type:        principalType,
				ID:          claims.BaseClaims.ID,
				AuthorityID: claims.AuthorityId,
			})
		}
		c.Next()
	}
}
