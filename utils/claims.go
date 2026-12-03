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
	domain := GetCookieDomain(c.Request.Host)
	c.SetCookie("x-token", "", -1, "/", domain, false, false)
}

func SetToken(c *gin.Context, token string, maxAge int) {
	domain := GetCookieDomain(c.Request.Host)
	c.SetCookie("x-token", token, maxAge, "/", domain, false, false)
}

func GetCookieDomain(rawHost string) string {
	host := rawHost
	if h, _, err := net.SplitHostPort(rawHost); err == nil {
		host = h
	} else {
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
func LoginTokenWithAuthority(user system.Login, authorityID uint) (token string, claims systemReq.CustomClaims, err error) {
	return loginTokenWith(user, authorityID, NewJWT())
}
func LoginCustomerToken(user system.Login) (token string, claims systemReq.CustomClaims, err error) {
	return loginTokenWith(user, constants.AuthorityUser, NewCustomerJWT())
}
func LoginAgentToken(user system.Login) (token string, claims systemReq.CustomClaims, err error) {
	return loginTokenWith(user, constants.AuthorityAgent, NewAgentJWT())
}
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

type sessionEpochProvider interface {
	GetSessionEpoch() uint
}

func sessionEpochOf(user system.Login) uint {
	if p, ok := user.(sessionEpochProvider); ok {
		return p.GetSessionEpoch()
	}
	return 0
}
func GetBxClaims(c *gin.Context) (*bxapiReq.CustomClaims, error) {
	token := GetToken(c)
	j := NewBxJWT()
	claims, err := j.ParseToken(token)
	if err != nil {
		global.GVA_LOG.Error("Failed to get information from Gin's Context after parsing with jwt, please check if the request header contains x-token and claims is in the correct structure")
	}
	return claims, err
}
