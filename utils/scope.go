package utils

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/mo7amed4522/tayara_api/global"
)

// ScopeKind says which rows a list/read is allowed to see. The zero value is
// ScopeInvalid on purpose: a scope that was never set is a programming error,
// not "everything".
type ScopeKind int

const (
	// ScopeInvalid is the zero value: no scope was chosen. Services refuse it.
	ScopeInvalid ScopeKind = iota
	// ScopeAll is the admin-level scope: every row is visible.
	ScopeAll
	// ScopeVendor scopes to a vendor account (reserved for Phase 3).
	ScopeVendor
	// ScopeAgent scopes to rows owned by one agent.
	ScopeAgent
	// ScopeCustomer scopes to rows owned by one customer.
	ScopeCustomer
	// ScopeSelf scopes to rows owned by the principal itself.
	ScopeSelf
)

// ErrUnscopedRead is what a service returns when it is asked for rows with no
// scope. Handlers translate it to 403: the caller is authenticated, but the
// read was not scoped to anything.
var ErrUnscopedRead = errors.New("unscoped read refused")

// Scope is the caller-chosen visibility of a list/read. It replaces the old
// bare-uint convention where 0 silently meant "all rows".
type Scope struct {
	// Kind is which rows are visible.
	Kind ScopeKind
	// ID is the owner id for ScopeAgent, ScopeCustomer and ScopeSelf.
	ID uint
	// VendorID is the vendor id for ScopeVendor (Phase 3).
	VendorID uint
}

// ScopeForAll returns the admin-level scope: see everything.
//
// Only call it from a handler whose route is gated for a role that is meant to
// see all rows. It is never a default.
func ScopeForAll() Scope {
	return Scope{Kind: ScopeAll}
}

// ScopeForAgent returns a scope limited to one agent's rows.
func ScopeForAgent(agentID uint) Scope {
	return Scope{Kind: ScopeAgent, ID: agentID}
}

// ScopeForCustomer returns a scope limited to one customer's rows.
func ScopeForCustomer(customerID uint) Scope {
	return Scope{Kind: ScopeCustomer, ID: customerID}
}

// ScopeForSelf returns a scope limited to the principal's own rows.
func ScopeForSelf(id uint) Scope {
	return Scope{Kind: ScopeSelf, ID: id}
}

// ScopeForPrincipal derives the scope of an authenticated principal.
//
// A system admin is NOT mapped to ScopeAll: Casbin already decided which routes
// the admin's role may reach, and "this route is admin" does not mean "every
// row on it". An admin handler that is meant to list everything passes
// ScopeForAll explicitly; otherwise admin reads stay limited to the principal's
// own rows. A machine (PrincipalSystem) and an unset principal map to
// ScopeInvalid so they fail closed.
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

// ScopeFromContext derives the scope from the principal installed by the auth
// guard. It reports false when no principal is set, so a handler can refuse
// instead of passing ScopeInvalid into a service.
func ScopeFromContext(c *gin.Context) (Scope, bool) {
	p, ok := GetPrincipal(c)
	if !ok {
		return Scope{}, false
	}
	return ScopeForPrincipal(p), true
}

// IsAll reports whether the scope is the admin-level "see everything" scope.
func (s Scope) IsAll() bool {
	return s.Kind == ScopeAll
}

// IsZero reports whether no scope was chosen (the fail-closed value).
func (s Scope) IsZero() bool {
	return s.Kind == ScopeInvalid
}

// MustNotBeZero panics when no scope was chosen. It is for code paths that must
// never run unscoped, independent of the deployment environment.
func (s Scope) MustNotBeZero(context string) {
	if s.IsZero() {
		panic("unscoped read: " + context)
	}
}

// Check is the enforcement point every scoped service calls first.
//
// In a development environment ("local" or "develop", the values config.yaml
// uses) an unscoped read panics so the bug is visible immediately. In release
// (config.release*.yaml sets "release") it returns ErrUnscopedRead, which the
// handler turns into 403.
func (s Scope) Check(context string) error {
	if s.IsZero() {
		if global.GVA_CONFIG.System.Env == "local" || global.GVA_CONFIG.System.Env == "develop" {
			panic("unscoped read: " + context)
		}
		return ErrUnscopedRead
	}
	return nil
}
