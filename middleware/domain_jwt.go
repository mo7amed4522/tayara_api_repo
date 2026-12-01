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

// sessionRevokedMessage is the exact text a client sees when its token survives a password
// reset. It is deliberately actionable: the credentials were changed, so the client must log
// in here — it must not look like a malformed token or a server bug.
const sessionRevokedMessage = "session expired, please log in again"

// domainJWTAuth handles JWT authentication for domain-specific token headers.
// For SystemTokenHeader (S-token) it also checks the token blacklist so that
// logged-out admin tokens are immediately invalidated.

const (
	BxTokenHeader     = "X-token"
	ManageTokenHeader = "A-token"
	SystemTokenHeader = "S-token"
)

// BxDomainJWTAuth guards the customer (X-token) domain: customer signing key,
// BxAPI audience, PrincipalCustomer.
func BxDomainJWTAuth() gin.HandlerFunc {
	return domainJWTAuth(BxTokenHeader, "bxClaims", "bxUserID", utils.PrincipalCustomer, utils.NewCustomerJWT)
}

// ManageJWTAuth guards the agent (A-token) domain: agent signing key, AgentAPI
// audience, PrincipalAgent. It is the agent guard, never the admin one.
func ManageJWTAuth() gin.HandlerFunc {
	return domainJWTAuth(ManageTokenHeader, "manageClaims", "manageUserID", utils.PrincipalAgent, utils.NewAgentJWT)
}

// SystemJWTAuth guards the admin (S-token) domain: system signing key, GVA
// audience, PrincipalSystemAdmin.
func SystemJWTAuth() gin.HandlerFunc {
	return domainJWTAuth(SystemTokenHeader, "claims", "systemUserID", utils.PrincipalSystemAdmin, utils.NewJWT)
}

// SupportJWTAuth accepts either a customer X-token or a staff S-token. Routes that both sides
// share must be registered once, because gin rejects the same method+path a second time on the
// same engine even when the guards differ.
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

// domainJWTAuth builds a domain-scoped JWT guard. principalType names the actor
// space the guard resolves and parser supplies the parser holding that domain's
// signing key and expected audience, so a token minted for one domain cannot be
// verified by another domain's guard.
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
		// Check blacklist so logout is effective immediately for all token types.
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
			// Generic message: never reveal whether the signature, audience,
			// issuer or algorithm check failed (no oracle).
			response.NoAuth("Not logged in or illegal access", c)
			c.Abort()
			return
		}
		// PH1-9: a password reset increments the account's session epoch; any token minted
		// under an older epoch is dead, on every domain and every device. Checked for every
		// domainJWTAuth call, so there is no route where a stale session still works.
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
		// Tag the request with a typed principal so downstream code can tell the
		// admin/agent/customer id spaces apart instead of comparing bare integers.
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
