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

// PublishPickupSlotUseCase publishes a slot.
type PublishPickupSlotUseCase struct {
	slots repositories.PickupSlotRepository
	audit audit.Recorder
}

func NewPublishPickupSlotUseCase(slots repositories.PickupSlotRepository, recorder audit.Recorder) *PublishPickupSlotUseCase {
	return &PublishPickupSlotUseCase{slots: slots, audit: recorder}
}

func (uc *PublishPickupSlotUseCase) Execute(ctx context.Context, actor dto.Actor, id uuid.UUID) (*dto.PickupSlotOutput, error) {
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
	if !slot.Status.CanPublish() {
		return nil, ordererrors.ErrPickupSlotInvalidState()
	}
	slot.Status = orderconstants.PickupSlotStatusPublished
	if err := uc.slots.UpdateSlot(ctx, slot); err != nil {
		return nil, err
	}
	if err := recordMenuAudit(ctx, uc.audit, actor.AccountID, "pickup_slot.published", "pickup_slot", slot.ID.String(), nil); err != nil {
		return nil, err
	}
	return mapper.ToPickupSlotOutput(slot), nil
}
