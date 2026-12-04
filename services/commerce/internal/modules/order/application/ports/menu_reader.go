package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// EffectiveMenuItem is the published menu data needed to price an order.
// PriceSource is GLOBAL or OVERRIDE; EffectivePrice is already resolved.
type EffectiveMenuItem struct {
	ID             uuid.UUID
	Name           string
	EffectivePrice int64
	PriceSource    string
	Available      bool
}

// PickupSlotInfo is the slot data owned by the Menu feature.
type PickupSlotInfo struct {
	ID        uuid.UUID
	BranchID  uuid.UUID
	StartAt   time.Time
	EndAt     time.Time
	Capacity  int
	Reserved  int
	Available bool
}

// MenuReader reads published menu and pickup-slot data from the Menu feature.
// It MUST NOT be implemented by reading another service's database.
type MenuReader interface {
	GetEffectiveMenu(ctx context.Context, branchID uuid.UUID, itemIDs []uuid.UUID) ([]EffectiveMenuItem, error)
	GetPickupSlot(ctx context.Context, slotID uuid.UUID) (PickupSlotInfo, error)
	ReservePickupSlot(ctx context.Context, slotID, orderID uuid.UUID, ttl time.Duration) (reservationID uuid.UUID, err error)
	ReleasePickupSlot(ctx context.Context, orderID uuid.UUID) error
}
