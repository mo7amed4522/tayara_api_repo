package constants

// Casbin role subjects. These strings are the p-subject (V0) in the casbin_rule
// table: p, <role>, <path>, <method>. They are what CasbinHandler enforces and
// what an operator edits through the policy API.
const (
	RoleCEO      = "ceo"       // every admin route, including finance
	RoleOpsAdmin = "ops_admin" // catalog/booking/content operations, no finance
	RoleSupport  = "support"   // read-mostly: user/booking views, tickets, search
	RoleFinance  = "finance"   // payment, payout, commission, analytics, reconciliation
)

const (
	AuthorityOpsAdmin = AuthorityQuality // 5: ops/quality reviewer
	AuthorityFinance  = 6                // finance officer
)

var authorityRole = map[uint]string{
	AuthoritySystem:   RoleCEO,
	AuthorityOpsAdmin: RoleOpsAdmin,
	AuthoritySupport:  RoleSupport,
	AuthorityFinance:  RoleFinance,
}

// RoleForAuthority resolves the Casbin role for an admin authority id.
func RoleForAuthority(authorityID uint) (string, bool) {
	role, ok := authorityRole[authorityID]
	return role, ok
}

const CasbinModelText = `
		[request_definition]
		r = sub, obj, act
		
		[policy_definition]
		p = sub, obj, act
		
		[role_definition]
		g = _, _
		
		[policy_effect]
		e = some(where (p.eft == allow))
		
		[matchers]
		m = r.sub == p.sub && keyMatch2(r.obj,p.obj) && r.act == p.act
		`
