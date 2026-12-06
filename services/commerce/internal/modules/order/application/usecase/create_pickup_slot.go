package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/mapper"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
)

// CreatePickupSlotUseCase creates a draft branch pickup slot.
type CreatePickupSlotUseCase struct {
	slots repositories.PickupSlotRepository
	audit audit.Recorder
}

func NewCreatePickupSlotUseCase(slots repositories.PickupSlotRepository, recorder audit.Recorder) *CreatePickupSlotUseCase {
	return &CreatePickupSlotUseCase{slots: slots, audit: recorder}
}

func (uc *CreatePickupSlotUseCase) Execute(ctx context.Context, actor dto.Actor, input dto.CreatePickupSlotInput) (*dto.PickupSlotOutput, error) {
	if !canManageBranch(actor, input.BranchID) {
		return nil, ordererrors.ErrForbidden()
	}
	if input.StartAt.IsZero() || input.EndAt.IsZero() || !input.StartAt.Before(input.EndAt) || input.Capacity < 0 {
		return nil, ordererrors.ErrInvalidInput("validation.required")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	slot := &entities.PickupSlot{
		BranchID: input.BranchID,
		StartAt:  input.StartAt,
		EndAt:    input.EndAt,
		Capacity: input.Capacity,
		Status:   orderconstants.PickupSlotStatusDraft,
	}
	slot.ID = id
	if err := uc.slots.CreateSlot(ctx, slot); err != nil {
		return nil, err
	}
	if err := recordMenuAudit(ctx, uc.audit, actor.AccountID, "pickup_slot.created", "pickup_slot", slot.ID.String(), nil); err != nil {
		return nil, err
	}
	return mapper.ToPickupSlotOutput(slot), nil
}
