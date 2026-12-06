package constants

import (
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// IsInvitableRole reports whether an account invite may carry the role. Invites
// exist only for STAFF and MANAGER; GUARDIAN self-registers and ADMIN is seeded
// or granted directly.
func IsInvitableRole(role roleslug.RoleSlug) bool {
	return role == roleslug.Staff || role == roleslug.Manager
}

// IsValidRoleBranch reports whether the role/branch pair satisfies the
// account_role_grants check constraint: STAFF and MANAGER require a branch,
// GUARDIAN and ADMIN must not carry one.
func IsValidRoleBranch(role roleslug.RoleSlug, branchID *uuid.UUID) bool {
	if !role.IsValid() {
		return false
	}
	if role.IsBranchScoped() {
		return branchID != nil
	}
	return branchID == nil
}
