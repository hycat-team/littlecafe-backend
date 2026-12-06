package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/mapper"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
)

// ListPickupSlotsUseCase returns published pickup slots for a branch.
type ListPickupSlotsUseCase struct {
	slots    repositories.PickupSlotRepository
	branches ports.BranchReader
}

// NewListPickupSlotsUseCase wires the public slot use case.
func NewListPickupSlotsUseCase(slots repositories.PickupSlotRepository, branches ports.BranchReader) *ListPickupSlotsUseCase {
	return &ListPickupSlotsUseCase{slots: slots, branches: branches}
}

// Execute lists published slots in the requested range.
func (uc *ListPickupSlotsUseCase) Execute(ctx context.Context, input dto.ListPickupSlotsInput) (*dto.PickupSlotPage, error) {
	if input.BranchID == uuid.Nil {
		return nil, ordererrors.ErrInvalidInput("validation.required")
	}
	branch, err := uc.branches.GetBranch(ctx, input.BranchID)
	if err != nil {
		return nil, err
	}
	if !branch.Active {
		return nil, ordererrors.ErrNotFound()
	}

	limit := input.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	status := orderconstants.PickupSlotStatusPublished
	slots, err := uc.slots.ListSlots(ctx, repositories.PickupSlotFilter{
		BranchID: &input.BranchID,
		Status:   &status,
		From:     input.From,
		To:       input.To,
		Limit:    limit,
	})
	if err != nil {
		return nil, err
	}
	return &dto.PickupSlotPage{
		Items:   mapper.ToPickupSlotOutputs(slots),
		HasMore: len(slots) == limit,
	}, nil
}
