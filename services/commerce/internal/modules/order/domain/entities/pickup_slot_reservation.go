package entities

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// PickupSlotReservation tracks one capacity hold for a pre-order.
type PickupSlotReservation struct {
	sharedentities.BaseEntity

	SlotID     uuid.UUID                   `gorm:"type:uuid;not null;index"`
	OrderID    uuid.UUID                   `gorm:"type:uuid;not null;index"`
	Status     constants.ReservationStatus `gorm:"type:varchar(16);not null"`
	ExpiresAt  time.Time                   `gorm:"type:timestamp with time zone;not null"`
	ReleasedAt *time.Time                  `gorm:"type:timestamp with time zone"`
}

// TableName fixes the table name for GORM.
func (PickupSlotReservation) TableName() string { return "pickup_slot_reservations" }
