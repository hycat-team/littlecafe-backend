package roleslug

// RoleSlug is one of the four official system roles. GUEST is unauthenticated
// and is therefore not represented as a role.
type RoleSlug string

const (
	Guardian RoleSlug = "GUARDIAN"
	Staff    RoleSlug = "STAFF"
	Manager  RoleSlug = "MANAGER"
	Admin    RoleSlug = "ADMIN"
)

// IsValid reports whether the role is one of the official roles.
func (r RoleSlug) IsValid() bool {
	switch r {
	case Guardian, Staff, Manager, Admin:
		return true
	default:
		return false
	}
}

// IsBranchScoped reports whether the role requires a branch grant. GUARDIAN and
// ADMIN grants MUST NOT carry a branch.
func (r RoleSlug) IsBranchScoped() bool {
	return r == Staff || r == Manager
}
