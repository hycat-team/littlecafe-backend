package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// GrantRoleRequest grants a role to an existing account resolved by email.
type GrantRoleRequest struct {
	Email    string
	Role     roleslug.RoleSlug
	BranchID *uuid.UUID
	Reason   *string
}

// RevokeRoleGrantRequest carries the optional revoke reason.
type RevokeRoleGrantRequest struct {
	Reason *string
}

// RoleGrantView is the client-facing grant row with account and branch display
// data resolved by the use case.
type RoleGrantView struct {
	ID           uuid.UUID
	AccountID    uuid.UUID
	AccountEmail string
	Role         roleslug.RoleSlug
	BranchID     *uuid.UUID
	BranchName   *string
	GrantedBy    *uuid.UUID
	CreatedAt    time.Time
	RevokedAt    *time.Time
	RevokedBy    *uuid.UUID
	Reason       *string
}

// RoleGrantPage is one offset-paginated grant page.
type RoleGrantPage struct {
	Items      []RoleGrantView
	Page       int
	Limit      int
	TotalItems int64
}

// CreateBranchRequest creates a branch. Code is immutable and normalized to an
// uppercase slug by the use case.
type CreateBranchRequest struct {
	Code    string
	Name    string
	Address *string
	Phone   *string
}

// UpdateBranchRequest patches branch details. A nil field keeps the current
// value; an empty string clears an optional field.
type UpdateBranchRequest struct {
	Name    *string
	Address *string
	Phone   *string
}

// BranchView is the client-facing branch row.
type BranchView struct {
	ID         uuid.UUID
	Code       string
	Name       string
	Address    *string
	Phone      *string
	Status     constants.BranchStatus
	DisabledAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// BranchPage is one cursor-paginated branch page.
type BranchPage struct {
	Items      []BranchView
	NextCursor string
	HasMore    bool
}
