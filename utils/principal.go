package utils

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

// PrincipalType identifies which account space a Principal's ID belongs to.
// The actor tables keep independent id sequences, so a bare integer cannot say
// whether "7" means an admin, an agent or a customer.
type PrincipalType int

const (
	// PrincipalNone is the zero value: the request has no resolved principal.
	PrincipalNone PrincipalType = iota
	// PrincipalSystemAdmin is a staff account in sys_admin_profile.
	PrincipalSystemAdmin
	// PrincipalAgent is an agent account in dx_agent_profile.
	PrincipalAgent
	// PrincipalCustomer is an end-user account in bx_user_profile.
	PrincipalCustomer
	// PrincipalSystem is a machine/API-key caller. Reserved; nothing issues it yet.
	PrincipalSystem
)

// principalContextKey is an unexported, uncomparable-by-name key so a handler cannot
// forge a principal by writing to a guessed string key on the gin.Context.
type principalContextKey struct{}

var principalKey = principalContextKey{}

// Principal is the authenticated actor of a request: what kind of account it is
// and the id of that account within its own table.
type Principal struct {
	// Type is the account space ID belongs to.
	Type PrincipalType
	// ID is the primary key within the table named by Type
	// (sys_admin_profile.id, dx_agent_profile.id or bx_user_profile.id).
	ID uint
	// VendorID is non-zero only when Type is PrincipalAgent and the agent belongs
	// to a vendor account. Reserved for Phase 3; always zero for now.
	VendorID uint
	// AuthorityID mirrors the Casbin authority id carried in the token claims.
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

// String renders the principal for logs and audit lines: "admin:7", "agent:42",
// "customer:103", "system:1" or "none".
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

// SetPrincipal stores p on the request context.
//
// It is called from authentication middleware only. Handlers must treat the
// principal as read-only and never set it themselves.
func SetPrincipal(c *gin.Context, p Principal) {
	if c == nil {
		return
	}
	c.Set(principalKey, p)
}

// GetPrincipalID returns the id of the authenticated principal when its type is
// want, and reports false otherwise (including when no principal is set).
//
// It is the read site for handlers that require a specific actor domain: the
// guard has already rejected any other token type, so a false result means the
// request never passed the guard for this domain.
func GetPrincipalID(c *gin.Context, want PrincipalType) (uint, bool) {
	p, ok := GetPrincipal(c)
	if !ok || p.Type != want {
		return 0, false
	}
	return p.ID, true
}

// GetPrincipalAuthorityID returns the Casbin authority id of the stored principal,
// or 0 when no principal is set.
func GetPrincipalAuthorityID(c *gin.Context) uint {
	p, ok := GetPrincipal(c)
	if !ok {
		return 0
	}
	return p.AuthorityID
}

// GetPrincipal returns the principal stored on the request context.
//
// It reports false when no principal was set such as on a public route. It never
// parses the token itself and never guesses a type: an unauthenticated request
// yields (Principal{}, false) rather than a zero-typed actor.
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
