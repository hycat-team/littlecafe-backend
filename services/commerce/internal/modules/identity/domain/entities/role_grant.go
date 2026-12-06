package entities

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// RoleGrant is one account/role/branch grant. A revoked grant is retained as
// history; a new active grant is created instead of mutating role or branch.
type RoleGrant struct {
	sharedentities.BaseEntity

	AccountID uuid.UUID         `gorm:"column:account_id;type:uuid;not null"`
	RoleSlug  roleslug.RoleSlug `gorm:"column:role_slug;type:text;not null"`
	BranchID  *uuid.UUID        `gorm:"column:branch_id;type:uuid"`
	GrantedBy *uuid.UUID        `gorm:"column:granted_by;type:uuid"`
	RevokedAt *time.Time        `gorm:"column:revoked_at;type:timestamptz"`
	RevokedBy *uuid.UUID        `gorm:"column:revoked_by;type:uuid"`
	Reason    *string           `gorm:"column:reason;type:text"`
}

// NewRoleGrant builds an active grant with a UUIDv7 identifier.
func NewRoleGrant(accountID uuid.UUID, role roleslug.RoleSlug, branchID, grantedBy *uuid.UUID, reason *string) (*RoleGrant, error) {
	grantID, err := newID()
	if err != nil {
		return nil, err
	}
	return &RoleGrant{
		BaseEntity: sharedentities.BaseEntity{ID: grantID, CreatedAt: nowUTC()},
		AccountID:  accountID,
		RoleSlug:   role,
		BranchID:   branchID,
		GrantedBy:  grantedBy,
		Reason:     reason,
	}, nil
}

// TableName returns the schema-qualified table name.
func (RoleGrant) TableName() string {
	return "identity.account_role_grants"
}

// IsActive reports whether the grant has not been revoked.
func (g RoleGrant) IsActive() bool {
	return g.RevokedAt == nil
}
