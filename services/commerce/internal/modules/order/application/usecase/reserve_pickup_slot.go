package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
)

const defaultReservationTTL = 15 * time.Minute

// ReservePickupSlotUseCase holds capacity for a pre-order.
type ReservePickupSlotUseCase struct {
	slots repositories.PickupSlotRepository
	audit audit.Recorder
}

func NewReservePickupSlotUseCase(slots repositories.PickupSlotRepository, recorder audit.Recorder) *ReservePickupSlotUseCase {
	return &ReservePickupSlotUseCase{slots: slots, audit: recorder}
}

func (uc *ReservePickupSlotUseCase) Execute(ctx context.Context, input dto.ReservePickupSlotInput) (*dto.ReservationOutput, error) {
	if input.SlotID == uuid.Nil || input.OrderID == uuid.Nil {
		return nil, ordererrors.ErrInvalidInput("validation.required")
	}
	ttl := input.TTL
	if ttl <= 0 {
		ttl = defaultReservationTTL
	}
	reservation, err := uc.slots.Reserve(ctx, input.SlotID, input.OrderID, time.Now().Add(ttl))
	if err != nil {
		if errors.Is(err, repositories.ErrSlotFull) {
			return nil, ordererrors.ErrPickupSlotFull()
		}
		return nil, err
	}
	if err := recordMenuAudit(ctx, uc.audit, uuid.Nil, "pickup_slot.reserved", "pickup_slot", input.SlotID.String(), map[string]any{
		"orderId": input.OrderID.String(),
	}); err != nil {
		return nil, err
	}
	return &dto.ReservationOutput{
		ID:        reservation.ID,
		SlotID:    reservation.SlotID,
		OrderID:   reservation.OrderID,
		Status:    reservation.Status,
		ExpiresAt: reservation.ExpiresAt,
	}, nil
}
