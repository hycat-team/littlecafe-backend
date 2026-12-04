package entities

import (
	"time"

	"github.com/google/uuid"

	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// GuardianLink grants one guardian access to one child. A revoked link is kept
// as history; at most one active link exists per guardian/child pair.
type GuardianLink struct {
	sharedentities.BaseEntity

	GuardianID uuid.UUID  `gorm:"column:guardian_id;type:uuid;not null"`
	ChildID    uuid.UUID  `gorm:"column:child_id;type:uuid;not null"`
	RevokedAt  *time.Time `gorm:"column:revoked_at;type:timestamptz"`
}

// NewGuardianLink builds an active link with a UUIDv7 identifier.
func NewGuardianLink(guardianID, childID uuid.UUID) (*GuardianLink, error) {
	linkID, err := newID()
	if err != nil {
		return nil, err
	}
	return &GuardianLink{
		BaseEntity: sharedentities.BaseEntity{ID: linkID, CreatedAt: nowUTC()},
		GuardianID: guardianID,
		ChildID:    childID,
	}, nil
}

// TableName returns the schema-qualified table name.
func (GuardianLink) TableName() string {
	return "identity.guardian_links"
}

// IsActive reports whether the link has not been revoked.
func (l GuardianLink) IsActive() bool {
	return l.RevokedAt == nil
}
