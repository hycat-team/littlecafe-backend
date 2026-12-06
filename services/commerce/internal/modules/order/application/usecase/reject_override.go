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
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
)

// RejectOverrideUseCase lets Admin reject an override.
type RejectOverrideUseCase struct {
	menu  repositories.MenuRepository
	audit audit.Recorder
}

func NewRejectOverrideUseCase(menu repositories.MenuRepository, recorder audit.Recorder) *RejectOverrideUseCase {
	return &RejectOverrideUseCase{menu: menu, audit: recorder}
}

func (uc *RejectOverrideUseCase) Execute(ctx context.Context, actor dto.Actor, id uuid.UUID) (*dto.OverrideOutput, error) {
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
	if !override.Status.CanReject() {
		return nil, ordererrors.ErrOverrideConflict()
	}
	now := time.Now()
	override.Status = orderconstants.OverrideStatusRejected
	override.ApprovedBy = &actor.AccountID
	override.ApprovedAt = &now
	if err := uc.menu.UpdateOverride(ctx, override); err != nil {
		return nil, err
	}
	if err := recordMenuAudit(ctx, uc.audit, actor.AccountID, "menu_override.rejected", "menu_override", override.ID.String(), nil); err != nil {
		return nil, err
	}
	return mapper.ToOverrideOutput(override), nil
}
