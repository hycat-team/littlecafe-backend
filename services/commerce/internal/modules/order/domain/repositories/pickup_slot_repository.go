package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
)

// PickupSlotFilter filters pickup slot lists.
type PickupSlotFilter struct {
	BranchID *uuid.UUID
	Status   *constants.PickupSlotStatus
	From     *time.Time
	To       *time.Time
	Limit    int
}

// PickupSlotRepository is the persistence port for slots and reservations.
type PickupSlotRepository interface {
	GetSlotByID(ctx context.Context, id uuid.UUID) (*entities.PickupSlot, error)
	ListSlots(ctx context.Context, filter PickupSlotFilter) ([]*entities.PickupSlot, error)
	CreateSlot(ctx context.Context, slot *entities.PickupSlot) error
	UpdateSlot(ctx context.Context, slot *entities.PickupSlot) error

	Reserve(ctx context.Context, slotID, orderID uuid.UUID, expiresAt time.Time) (*entities.PickupSlotReservation, error)
	Release(ctx context.Context, orderID uuid.UUID) error
	GetReservationByOrder(ctx context.Context, orderID uuid.UUID) (*entities.PickupSlotReservation, error)
	ExpireHeld(ctx context.Context, now time.Time, limit int) (int, error)
}
