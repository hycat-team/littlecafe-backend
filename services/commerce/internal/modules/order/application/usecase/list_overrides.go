package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/mapper"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
)

// ListOverridesUseCase returns overrides for a menu item/branch.
type ListOverridesUseCase struct {
	menu repositories.MenuRepository
}

func NewListOverridesUseCase(menu repositories.MenuRepository) *ListOverridesUseCase {
	return &ListOverridesUseCase{menu: menu}
}

func (uc *ListOverridesUseCase) Execute(ctx context.Context, actor dto.Actor, menuItemID, branchID uuid.UUID) (*dto.OverridePage, error) {
	if !canManageBranch(actor, branchID) {
		return nil, ordererrors.ErrForbidden()
	}
	if _, err := uc.menu.GetItemByID(ctx, menuItemID); err != nil {
		return nil, ordererrors.ErrNotFound()
	}
	overrides, err := uc.menu.ListOverrides(ctx, menuItemID, branchID)
	if err != nil {
		return nil, err
	}
	return &dto.OverridePage{Items: mapper.ToOverrideOutputs(overrides)}, nil
}
