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
	sharedrepositories "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
)

// ApproveOverrideUseCase lets Admin approve and supersede an override.
type ApproveOverrideUseCase struct {
	menu  repositories.MenuRepository
	uow   sharedrepositories.IUnitOfWork
	audit audit.Recorder
}

func NewApproveOverrideUseCase(
	menu repositories.MenuRepository,
	uow sharedrepositories.IUnitOfWork,
	recorder audit.Recorder,
) *ApproveOverrideUseCase {
	return &ApproveOverrideUseCase{menu: menu, uow: uow, audit: recorder}
}

func (uc *ApproveOverrideUseCase) Execute(ctx context.Context, actor dto.Actor, id uuid.UUID) (*dto.OverrideOutput, error) {
	if !isAdmin(actor) {
		return nil, ordererrors.ErrForbidden()
	}
	override, err := uc.menu.GetOverrideByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ordererrors.ErrNotFound()
		}
		return nil, err
	}
	if !override.Status.CanApprove() {
		return nil, ordererrors.ErrOverrideConflict()
	}

	var previous *entities.BranchMenuOverride
	if active, activeErr := uc.menu.GetActiveOverride(ctx, override.MenuItemID, override.BranchID, override.EffectiveAt); activeErr == nil {
		previous = active
	} else if !errors.Is(activeErr, gorm.ErrRecordNotFound) {
		return nil, activeErr
	}
	if previous != nil && !override.EffectiveAt.After(previous.EffectiveAt) {
		return nil, ordererrors.ErrOverrideConflict()
	}

	now := time.Now()
	if err := uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if previous != nil {
			previous.Status = orderconstants.OverrideStatusSuperseded
			previous.SupersededAt = &override.EffectiveAt
			if err := uc.menu.UpdateOverride(txCtx, previous); err != nil {
				return err
			}
		}
		override.Status = orderconstants.OverrideStatusApproved
		override.ApprovedBy = &actor.AccountID
		override.ApprovedAt = &now
		return uc.menu.UpdateOverride(txCtx, override)
	}); err != nil {
		return nil, err
	}

	if err := recordMenuAudit(ctx, uc.audit, actor.AccountID, "menu_override.approved", "menu_override", override.ID.String(), nil); err != nil {
		return nil, err
	}
	return mapper.ToOverrideOutput(override), nil
}
