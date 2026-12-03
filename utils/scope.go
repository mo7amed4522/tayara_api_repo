package utils

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/mo7amed4522/tayara_api/global"
)

type ScopeKind int

const (
	ScopeInvalid ScopeKind = iota
	ScopeAll
	ScopeVendor
	ScopeAgent
	ScopeCustomer
	ScopeSelf
)

var ErrUnscopedRead = errors.New("unscoped read refused")

type Scope struct {
	Kind     ScopeKind
	ID       uint
	VendorID uint
}

func ScopeForAll() Scope {
	return Scope{Kind: ScopeAll}
}

func ScopeForAgent(agentID uint) Scope {
	return Scope{Kind: ScopeAgent, ID: agentID}
}

func ScopeForCustomer(customerID uint) Scope {
	return Scope{Kind: ScopeCustomer, ID: customerID}
}

func ScopeForSelf(id uint) Scope {
	return Scope{Kind: ScopeSelf, ID: id}
}

func ScopeForPrincipal(p Principal) Scope {
	switch p.Type {
	case PrincipalAgent:
		return ScopeForAgent(p.ID)
	case PrincipalCustomer:
		return ScopeForCustomer(p.ID)
	case PrincipalSystemAdmin:
		return ScopeForSelf(p.ID)
	default:
		return Scope{}
	}
}

func ScopeFromContext(c *gin.Context) (Scope, bool) {
	p, ok := GetPrincipal(c)
	if !ok {
		return Scope{}, false
	}
	return ScopeForPrincipal(p), true
}

func (s Scope) IsAll() bool {
	return s.Kind == ScopeAll
}

func (s Scope) IsZero() bool {
	return s.Kind == ScopeInvalid
}

func (s Scope) MustNotBeZero(context string) {
	if s.IsZero() {
		panic("unscoped read: " + context)
	}
}

func (s Scope) Check(context string) error {
	if s.IsZero() {
		if global.GVA_CONFIG.System.Env == "local" || global.GVA_CONFIG.System.Env == "develop" {
			panic("unscoped read: " + context)
		}
		return ErrUnscopedRead
	}
	return nil
}
