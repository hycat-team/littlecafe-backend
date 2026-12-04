package entities

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// ChildProfile is the minimal child record owned by Identity. It stores no
// full name, email, phone, avatar or address and has no login of its own.
type ChildProfile struct {
	sharedentities.AuditableEntity

	Nickname    string                `gorm:"column:nickname;type:text;not null"`
	DateOfBirth time.Time             `gorm:"column:date_of_birth;type:date;not null"`
	Gender      constants.Gender      `gorm:"column:gender;type:text;not null"`
	Status      constants.ChildStatus `gorm:"column:status;type:text;not null;default:'ACTIVE'"`
	CreatedBy   uuid.UUID             `gorm:"column:created_by;type:uuid;not null"`
}

// NewChildProfile builds an ACTIVE child profile with a UUIDv7 identifier.
func NewChildProfile(nickname string, dateOfBirth time.Time, gender constants.Gender, createdBy uuid.UUID) (*ChildProfile, error) {
	childID, err := newID()
	if err != nil {
		return nil, err
	}
	now := nowUTC()
	return &ChildProfile{
		AuditableEntity: sharedentities.AuditableEntity{
			BaseEntity: sharedentities.BaseEntity{ID: childID, CreatedAt: now},
			UpdatedAt:  now,
		},
		Nickname:    nickname,
		DateOfBirth: dateOfBirth,
		Gender:      gender,
		Status:      constants.ChildStatusActive,
		CreatedBy:   createdBy,
	}, nil
}

// TableName returns the schema-qualified table name.
func (ChildProfile) TableName() string {
	return "identity.child_profiles"
}

// IsActive reports whether the profile is active.
func (c ChildProfile) IsActive() bool {
	return c.Status == constants.ChildStatusActive
}
