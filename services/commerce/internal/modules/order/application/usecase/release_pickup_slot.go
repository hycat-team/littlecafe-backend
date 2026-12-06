package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
)

// ReleasePickupSlotUseCase releases capacity for a canceled/failed order.
type ReleasePickupSlotUseCase struct {
	slots repositories.PickupSlotRepository
	audit audit.Recorder
}

func NewReleasePickupSlotUseCase(slots repositories.PickupSlotRepository, recorder audit.Recorder) *ReleasePickupSlotUseCase {
	return &ReleasePickupSlotUseCase{slots: slots, audit: recorder}
}

func (uc *ReleasePickupSlotUseCase) Execute(ctx context.Context, input dto.ReleasePickupSlotInput) error {
	if input.OrderID == uuid.Nil {
		return ordererrors.ErrInvalidInput("validation.required")
	}
	if err := uc.slots.Release(ctx, input.OrderID); err != nil {
		return err
	}
	return recordMenuAudit(ctx, uc.audit, uuid.Nil, "pickup_slot.released", "pickup_slot", input.OrderID.String(), nil)
}
