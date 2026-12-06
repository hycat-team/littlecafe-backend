package entities

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// PickupSlot is a branch pre-order pickup window with capacity.
type PickupSlot struct {
	sharedentities.AuditableEntity

	BranchID uuid.UUID                  `gorm:"type:uuid;not null;index"`
	StartAt  time.Time                  `gorm:"type:timestamp with time zone;not null"`
	EndAt    time.Time                  `gorm:"type:timestamp with time zone;not null"`
	Capacity int                        `gorm:"not null;default:0"`
	Reserved int                        `gorm:"not null;default:0"`
	Status   constants.PickupSlotStatus `gorm:"type:varchar(16);not null"`
}

// TableName fixes the table name for GORM.
func (PickupSlot) TableName() string { return "pickup_slots" }
