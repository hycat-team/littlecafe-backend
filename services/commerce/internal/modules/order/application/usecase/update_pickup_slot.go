package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/mapper"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
)

// UpdatePickupSlotUseCase patches a slot without reducing below reserved.
type UpdatePickupSlotUseCase struct {
	slots repositories.PickupSlotRepository
	audit audit.Recorder
}

func NewUpdatePickupSlotUseCase(slots repositories.PickupSlotRepository, recorder audit.Recorder) *UpdatePickupSlotUseCase {
	return &UpdatePickupSlotUseCase{slots: slots, audit: recorder}
}

func (uc *UpdatePickupSlotUseCase) Execute(ctx context.Context, actor dto.Actor, id uuid.UUID, input dto.UpdatePickupSlotInput) (*dto.PickupSlotOutput, error) {
	slot, err := uc.slots.GetSlotByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ordererrors.ErrNotFound()
		}
		return nil, err
	}
	if !canManageBranch(actor, slot.BranchID) {
		return nil, ordererrors.ErrForbidden()
	}
	if slot.Status == orderconstants.PickupSlotStatusArchived {
		return nil, ordererrors.ErrPickupSlotInvalidState()
	}
	if input.StartAt != nil {
		slot.StartAt = *input.StartAt
	}
	if input.EndAt != nil {
		slot.EndAt = *input.EndAt
	}
	if input.Capacity != nil {
		if *input.Capacity < 0 || *input.Capacity < slot.Reserved {
			return nil, ordererrors.ErrCapacityBelowReserved()
		}
		slot.Capacity = *input.Capacity
	}
	if !slot.StartAt.Before(slot.EndAt) {
		return nil, ordererrors.ErrInvalidInput("validation.required")
	}
	if err := uc.slots.UpdateSlot(ctx, slot); err != nil {
		return nil, err
	}
	if err := recordMenuAudit(ctx, uc.audit, actor.AccountID, "pickup_slot.updated", "pickup_slot", slot.ID.String(), nil); err != nil {
		return nil, err
	}
	return mapper.ToPickupSlotOutput(slot), nil
}
