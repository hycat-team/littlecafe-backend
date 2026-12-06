package entities

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// BranchMenuOverride is a branch-specific price for a menu item.
type BranchMenuOverride struct {
	sharedentities.AuditableEntity

	MenuItemID   uuid.UUID                `gorm:"type:uuid;not null;index"`
	BranchID     uuid.UUID                `gorm:"type:uuid;not null;index"`
	Price        int64                    `gorm:"not null;default:0"`
	EffectiveAt  time.Time                `gorm:"type:timestamp with time zone;not null"`
	Status       constants.OverrideStatus `gorm:"type:varchar(16);not null"`
	ProposedBy   uuid.UUID                `gorm:"type:uuid;not null"`
	ApprovedBy   *uuid.UUID               `gorm:"type:uuid"`
	ApprovedAt   *time.Time               `gorm:"type:timestamp with time zone"`
	SupersededAt *time.Time               `gorm:"type:timestamp with time zone"`
}

// TableName fixes the table name for GORM.
func (BranchMenuOverride) TableName() string { return "branch_menu_overrides" }
