package utils

import (
	"net"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	bxapiReq "github.com/mo7amed4522/tayara_api/model/bxapi/request"
	"github.com/mo7amed4522/tayara_api/model/system"
	systemReq "github.com/mo7amed4522/tayara_api/model/system/request"
)

func ClearToken(c *gin.Context) {
	// Add cookie x-token to the source web
	domain := GetCookieDomain(c.Request.Host)
	c.SetCookie("x-token", "", -1, "/", domain, false, false)
}

func SetToken(c *gin.Context, token string, maxAge int) {
	// Add cookie x-token to the source web
	domain := GetCookieDomain(c.Request.Host)
	c.SetCookie("x-token", token, maxAge, "/", domain, false, false)
}

// GetCookieDomain returns a domain suitable for use in `http.SetCookie`.
// It strips any port and returns empty string for IPs (so cookie becomes host-only).
func GetCookieDomain(rawHost string) string {
	host := rawHost
	if h, _, err := net.SplitHostPort(rawHost); err == nil {
		host = h
	} else {
		// handle IPv6 without brackets like "::1:8888"
		if strings.Count(rawHost, ":") > 1 {
			if i := strings.LastIndex(rawHost, ":"); i > 0 {
				host = rawHost[:i]
			}
		}
	}
	if net.ParseIP(host) != nil {
		return ""
	}
	return host
}

// GetToken returns the raw X-token from the cookie or the request header.
//
// It never parses the token and never treats it as identity: identity comes only
// from the guard-installed Principal. The previous version parsed the header with
// the admin key and refreshed the cookie opportunistically, which let an unguarded
// route accept a client-supplied token as an authenticated actor (finding S-2).
func GetToken(c *gin.Context) string {
	if token, _ := c.Cookie("x-token"); token != "" {
		return token
	}
	return c.Request.Header.Get("x-token")
}

func GetClaims(c *gin.Context) (*systemReq.CustomClaims, error) {
	token := GetToken(c)
	j := NewJWT()
	claims, err := j.ParseToken(token)
	if err != nil {
		global.GVA_LOG.Error("Failed to get information from Gin's Context after parsing with jwt, please check if the request header contains x-token and claims is in the correct structure")
	}
	return claims, err
}

// GetUserInfo Get the user role id from the Gin's Context after parsing with jwt
func GetUserInfo(c *gin.Context) *systemReq.CustomClaims {
	if claims, exists := c.Get("claims"); !exists {
		if cl, err := GetClaims(c); err != nil {
			return nil
		} else {
			return cl
		}
	} else {
		waitUse := claims.(*systemReq.CustomClaims)
		return waitUse
	}
}

// GetUserName Get the username from the Gin's Context after parsing with jwt
func GetUserName(c *gin.Context) string {
	if claims, exists := c.Get("claims"); !exists {
		if cl, err := GetClaims(c); err != nil {
			return ""
		} else {
			return cl.Username
		}
	} else {
		waitUse := claims.(*systemReq.CustomClaims)
		return waitUse.Username
	}
}

func LoginToken(user system.Login) (token string, claims systemReq.CustomClaims, err error) {
	return LoginTokenWithAuthority(user, 0)
}

// LoginTokenWithAuthority mints the JWT with the actor's RBAC authority id stamped into the
// claims (1=system admin, 2=agent, 3=end-user). The casbin enforcer keys permissions off this
// id (sub = authorityId), so every login should pass its role constant. Callers that don't care
// about enforcement may use LoginToken (authority 0).
func LoginTokenWithAuthority(user system.Login, authorityID uint) (token string, claims systemReq.CustomClaims, err error) {
	// Admin/system domain: the S-token signing key and the admin audience.
	return loginTokenWith(user, authorityID, NewJWT())
}

// LoginCustomerToken mints an X-token for an end user: the customer signing key
// and the BxAPI audience. Only BxDomainJWTAuth can verify the result.
func LoginCustomerToken(user system.Login) (token string, claims systemReq.CustomClaims, err error) {
	return loginTokenWith(user, constants.AuthorityUser, NewCustomerJWT())
}

// LoginAgentToken mints an A-token for a travel agent: the agent signing key and
// the AgentAPI audience. Only ManageJWTAuth can verify the result.
func LoginAgentToken(user system.Login) (token string, claims systemReq.CustomClaims, err error) {
	return loginTokenWith(user, constants.AuthorityAgent, NewAgentJWT())
}

// loginTokenWith is the single minting path shared by all three token families.
// The caller decides the domain by choosing the JWT (key + audience).
func loginTokenWith(user system.Login, authorityID uint, j *JWT) (token string, claims systemReq.CustomClaims, err error) {
	claims = j.CreateClaims(systemReq.BaseClaims{
		ID:           user.GetUserId(),
		NickName:     user.GetNickname(),
		Username:     user.GetUsername(),
		AuthorityId:  authorityID,
		SessionEpoch: sessionEpochOf(user),
	})
	token, err = j.CreateToken(claims)
	if err != nil {
		return
	}
	return
}

// sessionEpochProvider is implemented by the identity rows. It is deliberately NOT added to
// the system.Login interface: login adapters that do not carry a row (and their tests) keep
// compiling, and a missing implementation means epoch 0, the value of an account that has
// never reset its password.
type sessionEpochProvider interface {
	GetSessionEpoch() uint
}

func sessionEpochOf(user system.Login) uint {
	if p, ok := user.(sessionEpochProvider); ok {
		return p.GetSessionEpoch()
	}
	return 0
}

// GetBxClaims Get the bxapi claims from the Gin's Context after parsing with jwt
func GetBxClaims(c *gin.Context) (*bxapiReq.CustomClaims, error) {
	token := GetToken(c)
	j := NewBxJWT()
	claims, err := j.ParseToken(token)
	if err != nil {
		global.GVA_LOG.Error("Failed to get information from Gin's Context after parsing with jwt, please check if the request header contains x-token and claims is in the correct structure")
	}
	return claims, err
}
