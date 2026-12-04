package entities

import (
	"time"

	"github.com/google/uuid"

	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// RefreshSession is one opaque refresh token digest. Rotation marks the current
// row as rotated and issues a new row in the same family; reuse of a rotated
// row revokes the whole family.
type RefreshSession struct {
	sharedentities.BaseEntity

	AccountID   uuid.UUID  `gorm:"column:account_id;type:uuid;not null"`
	FamilyID    uuid.UUID  `gorm:"column:family_id;type:uuid;not null"`
	TokenDigest string     `gorm:"column:token_digest;type:text;not null"`
	ExpiresAt   time.Time  `gorm:"column:expires_at;type:timestamptz;not null"`
	RotatedAt   *time.Time `gorm:"column:rotated_at;type:timestamptz"`
	RevokedAt   *time.Time `gorm:"column:revoked_at;type:timestamptz"`
}

// NewRefreshSession builds an active refresh session with a UUIDv7 identifier.
func NewRefreshSession(accountID, familyID uuid.UUID, tokenDigest string, expiresAt time.Time) (*RefreshSession, error) {
	sessionID, err := newID()
	if err != nil {
		return nil, err
	}
	return &RefreshSession{
		BaseEntity:  sharedentities.BaseEntity{ID: sessionID, CreatedAt: nowUTC()},
		AccountID:   accountID,
		FamilyID:    familyID,
		TokenDigest: tokenDigest,
		ExpiresAt:   expiresAt,
	}, nil
}

// TableName returns the schema-qualified table name.
func (RefreshSession) TableName() string {
	return "identity.refresh_sessions"
}

// IsActive reports whether the session may still be used at the given time.
func (s RefreshSession) IsActive(now time.Time) bool {
	return s.RotatedAt == nil && s.RevokedAt == nil && s.ExpiresAt.After(now)
}
