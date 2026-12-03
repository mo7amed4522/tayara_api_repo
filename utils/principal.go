package utils

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

type PrincipalType int

const (
	PrincipalNone PrincipalType = iota
	PrincipalSystemAdmin
	PrincipalAgent
	PrincipalCustomer
	PrincipalSystem
)

type principalContextKey struct{}

var principalKey = principalContextKey{}

type Principal struct {
	Type        PrincipalType
	ID          uint
	VendorID    uint
	AuthorityID uint
}

// IsValid reports whether p carries a known, non-zero principal type.
func (p Principal) IsValid() bool {
	switch p.Type {
	case PrincipalSystemAdmin, PrincipalAgent, PrincipalCustomer, PrincipalSystem:
		return true
	default:
		return false
	}
}

// IsZero reports whether p is the empty principal.
func (p Principal) IsZero() bool {
	return p.Type == PrincipalNone
}

func (p Principal) String() string {
	switch p.Type {
	case PrincipalSystemAdmin:
		return fmt.Sprintf("admin:%d", p.ID)
	case PrincipalAgent:
		return fmt.Sprintf("agent:%d", p.ID)
	case PrincipalCustomer:
		return fmt.Sprintf("customer:%d", p.ID)
	case PrincipalSystem:
		return fmt.Sprintf("system:%d", p.ID)
	default:
		return "none"
	}
}

func SetPrincipal(c *gin.Context, p Principal) {
	if c == nil {
		return
	}
	c.Set(principalKey, p)
}

func GetPrincipalID(c *gin.Context, want PrincipalType) (uint, bool) {
	p, ok := GetPrincipal(c)
	if !ok || p.Type != want {
		return 0, false
	}
	return p.ID, true
}

func GetPrincipalAuthorityID(c *gin.Context) uint {
	p, ok := GetPrincipal(c)
	if !ok {
		return 0
	}
	return p.AuthorityID
}
func GetPrincipal(c *gin.Context) (Principal, bool) {
	if c == nil {
		return Principal{}, false
	}
	v, ok := c.Get(principalKey)
	if !ok {
		return Principal{}, false
	}
	p, ok := v.(Principal)
	if !ok {
		return Principal{}, false
	}
	return p, true
}
