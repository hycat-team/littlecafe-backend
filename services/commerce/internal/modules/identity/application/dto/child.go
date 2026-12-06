package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
)

// CreateChildRequest is the Guardian's minimal child profile payload.
type CreateChildRequest struct {
	Nickname    string
	DateOfBirth time.Time
	Gender      constants.Gender
}

// UpdateChildRequest patches mutable child fields; nil keeps the current value.
type UpdateChildRequest struct {
	Nickname    *string
	DateOfBirth *time.Time
	Gender      *constants.Gender
}

// GuardianLinkView is one link in a child detail response.
type GuardianLinkView struct {
	LinkID     uuid.UUID
	ChildID    uuid.UUID
	GuardianID uuid.UUID
	Status     constants.GuardianLinkStatus
	CreatedAt  time.Time
	RevokedAt  *time.Time
}

// ChildView is the child summary or detail payload.
type ChildView struct {
	ID            uuid.UUID
	Nickname      string
	DateOfBirth   time.Time
	Gender        constants.Gender
	Status        constants.ChildStatus
	CreatedAt     time.Time
	GuardianLinks []GuardianLinkView
}

// ChildPage is one cursor-paginated child page.
type ChildPage struct {
	Items      []ChildView
	NextCursor string
	HasMore    bool
}

// GuardianInviteView is the one-time invite code returned to the creator.
type GuardianInviteView struct {
	Code      string
	ExpiresAt time.Time
}

// AcceptGuardianInviteRequest accepts a one-time Guardian invite code.
type AcceptGuardianInviteRequest struct {
	Code string
}
