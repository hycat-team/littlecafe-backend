package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// CreateAccountInviteRequest invites a Staff or Manager by email.
type CreateAccountInviteRequest struct {
	Email    string
	Role     roleslug.RoleSlug
	BranchID uuid.UUID
}

// AccountInviteView is the client-facing invite row. Status is derived from the
// persisted state and expiresAt.
type AccountInviteView struct {
	ID         uuid.UUID
	Email      string
	Role       roleslug.RoleSlug
	BranchID   uuid.UUID
	InvitedBy  uuid.UUID
	Status     constants.InviteStatus
	ExpiresAt  time.Time
	AcceptedAt *time.Time
	CreatedAt  time.Time
}

// AccountInvitePage is one offset-paginated invite page.
type AccountInvitePage struct {
	Items      []AccountInviteView
	Page       int
	Limit      int
	TotalItems int64
}

// AcceptAccountInviteRequest accepts an invite. Identity fields are required
// only when the caller has no authenticated session.
type AcceptAccountInviteRequest struct {
	Token       string
	DisplayName *string
	Password    *string
	Phone       *string
}

// AccountInviteAcceptance is the accept response.
type AccountInviteAcceptance struct {
	InviteID       uuid.UUID
	AccountID      uuid.UUID
	AccountCreated bool
	Role           roleslug.RoleSlug
	BranchID       uuid.UUID
}
