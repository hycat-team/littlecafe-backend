package entities

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// AccountInvite is a durable Staff/Manager invitation. Expiry is derived from
// expires_at; an expired invite remains PENDING in the database.
type AccountInvite struct {
	sharedentities.BaseEntity

	Email       string                 `gorm:"column:email;type:text;not null"`
	RoleSlug    roleslug.RoleSlug      `gorm:"column:role_slug;type:text;not null"`
	BranchID    uuid.UUID              `gorm:"column:branch_id;type:uuid;not null"`
	InvitedBy   uuid.UUID              `gorm:"column:invited_by;type:uuid;not null"`
	TokenDigest string                 `gorm:"column:token_digest;type:text;not null"`
	ExpiresAt   time.Time              `gorm:"column:expires_at;type:timestamptz;not null"`
	Status      constants.InviteStatus `gorm:"column:status;type:text;not null"`
	AcceptedAt  *time.Time             `gorm:"column:accepted_at;type:timestamptz"`
	AcceptedBy  *uuid.UUID             `gorm:"column:accepted_by;type:uuid"`
	RevokedAt   *time.Time             `gorm:"column:revoked_at;type:timestamptz"`
}

// NewAccountInvite builds a PENDING invite with a UUIDv7 identifier.
func NewAccountInvite(email string, role roleslug.RoleSlug, branchID, invitedBy uuid.UUID, tokenDigest string, expiresAt time.Time) (*AccountInvite, error) {
	inviteID, err := newID()
	if err != nil {
		return nil, err
	}
	return &AccountInvite{
		BaseEntity:  sharedentities.BaseEntity{ID: inviteID, CreatedAt: nowUTC()},
		Email:       email,
		RoleSlug:    role,
		BranchID:    branchID,
		InvitedBy:   invitedBy,
		TokenDigest: tokenDigest,
		ExpiresAt:   expiresAt,
		Status:      constants.InviteStatusPending,
	}, nil
}

// TableName returns the schema-qualified table name.
func (AccountInvite) TableName() string {
	return "identity.account_invites"
}

// IsExpired reports whether a pending invite is past its expiry.
func (i AccountInvite) IsExpired(now time.Time) bool {
	return i.Status == constants.InviteStatusPending && !i.ExpiresAt.After(now)
}
