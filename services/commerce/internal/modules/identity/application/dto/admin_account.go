package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// AdminAccountView is the admin account summary or detail.
type AdminAccountView struct {
	ID           uuid.UUID
	Email        string
	DisplayName  string
	Phone        *string
	Status       constants.AccountStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Roles        []AccountRole
	GoogleLinked bool
	RoleGrants   []RoleGrantView
}

// AdminAccountPage is one offset-paginated admin account page.
type AdminAccountPage struct {
	Items      []AdminAccountView
	Page       int
	Limit      int
	TotalItems int64
}

// AdminAccountFilter is the admin search input.
type AdminAccountFilter struct {
	Email    string
	Status   constants.AccountStatus
	Role     roleslug.RoleSlug
	BranchID *uuid.UUID
}
