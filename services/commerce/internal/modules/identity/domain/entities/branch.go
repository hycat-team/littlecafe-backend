package entities

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// Branch is an operating unit. Its code is immutable and the branch is never
// deleted; disable/enable changes only the status.
type Branch struct {
	sharedentities.AuditableEntity

	Code       string                 `gorm:"column:code;type:text;not null"`
	Name       string                 `gorm:"column:name;type:text;not null"`
	Address    *string                `gorm:"column:address;type:text"`
	Phone      *string                `gorm:"column:phone;type:text"`
	Status     constants.BranchStatus `gorm:"column:status;type:text;not null;default:'ACTIVE'"`
	CreatedBy  *uuid.UUID             `gorm:"column:created_by;type:uuid"`
	DisabledAt *time.Time             `gorm:"column:disabled_at;type:timestamptz"`
}

// NewBranch builds an ACTIVE branch with a UUIDv7 identifier.
func NewBranch(code, name string, address, phone *string, createdBy *uuid.UUID) (*Branch, error) {
	branchID, err := newID()
	if err != nil {
		return nil, err
	}
	now := nowUTC()
	return &Branch{
		AuditableEntity: sharedentities.AuditableEntity{
			BaseEntity: sharedentities.BaseEntity{ID: branchID, CreatedAt: now},
			UpdatedAt:  now,
		},
		Code:      code,
		Name:      name,
		Address:   address,
		Phone:     phone,
		Status:    constants.BranchStatusActive,
		CreatedBy: createdBy,
	}, nil
}

// TableName returns the schema-qualified table name.
func (Branch) TableName() string {
	return "identity.branches"
}

// IsActive reports whether the branch accepts new branch-scoped operations.
func (b Branch) IsActive() bool {
	return b.Status == constants.BranchStatusActive
}
