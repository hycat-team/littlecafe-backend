package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/mapper"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
)

// ProposeOverrideUseCase lets a Manager propose a branch price.
type ProposeOverrideUseCase struct {
	menu  repositories.MenuRepository
	audit audit.Recorder
}

func NewProposeOverrideUseCase(menu repositories.MenuRepository, recorder audit.Recorder) *ProposeOverrideUseCase {
	return &ProposeOverrideUseCase{menu: menu, audit: recorder}
}

func (uc *ProposeOverrideUseCase) Execute(ctx context.Context, actor dto.Actor, input dto.ProposeOverrideInput) (*dto.OverrideOutput, error) {
	if !canProposeOverride(actor, input.BranchID) {
		return nil, ordererrors.ErrForbidden()
	}
	if input.Price < 0 || input.EffectiveAt.IsZero() {
		return nil, ordererrors.ErrInvalidInput("validation.required")
	}
	item, err := uc.menu.GetItemByID(ctx, input.MenuItemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ordererrors.ErrNotFound()
		}
		return nil, err
	}
	if item.Status != orderconstants.MenuItemStatusPublished {
		return nil, ordererrors.ErrMenuItemInvalidState()
	}
	active, activeErr := uc.menu.GetActiveOverride(ctx, input.MenuItemID, input.BranchID, input.EffectiveAt)
	if activeErr != nil && !errors.Is(activeErr, gorm.ErrRecordNotFound) {
		return nil, activeErr
	}
	if active != nil && !input.EffectiveAt.After(active.EffectiveAt) {
		return nil, ordererrors.ErrOverrideConflict()
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	override := &entities.BranchMenuOverride{
		MenuItemID:  input.MenuItemID,
		BranchID:    input.BranchID,
		Price:       input.Price,
		EffectiveAt: input.EffectiveAt,
		Status:      orderconstants.OverrideStatusProposed,
		ProposedBy:  actor.AccountID,
	}
	override.ID = id
	if err := uc.menu.CreateOverride(ctx, override); err != nil {
		return nil, err
	}
	if err := recordMenuAudit(ctx, uc.audit, actor.AccountID, "menu_override.proposed", "menu_override", override.ID.String(), map[string]any{
		"branchId":    input.BranchID.String(),
		"menuItemId":  input.MenuItemID.String(),
		"price":       input.Price,
		"effectiveAt": input.EffectiveAt.Format(time.RFC3339),
	}); err != nil {
		return nil, err
	}
	return mapper.ToOverrideOutput(override), nil
}
