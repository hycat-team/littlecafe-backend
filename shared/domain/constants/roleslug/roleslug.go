package roleslug

// RoleSlug is an account role identifier.
type RoleSlug string

const (
	// Guardian owns child/order/booking/wallet data. It is not branch-scoped.
	Guardian RoleSlug = "GUARDIAN"
	// Staff operates at a branch and requires a branch grant.
	Staff RoleSlug = "STAFF"
	// Manager manages a branch and requires a branch grant.
	Manager RoleSlug = "MANAGER"
	// Admin is platform-wide.
	Admin RoleSlug = "ADMIN"
	// User is the legacy scaffold role; do not extend it.
	User RoleSlug = "USER"
)
