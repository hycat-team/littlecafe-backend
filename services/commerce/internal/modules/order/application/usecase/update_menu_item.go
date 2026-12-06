package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/mapper"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
)

// UpdateMenuItemUseCase patches a draft/published menu item.
type UpdateMenuItemUseCase struct {
	menu  repositories.MenuRepository
	audit audit.Recorder
}

func NewUpdateMenuItemUseCase(menu repositories.MenuRepository, recorder audit.Recorder) *UpdateMenuItemUseCase {
	return &UpdateMenuItemUseCase{menu: menu, audit: recorder}
}

func (uc *UpdateMenuItemUseCase) Execute(ctx context.Context, actor dto.Actor, id uuid.UUID, input dto.UpdateMenuItemInput) (*dto.MenuItemOutput, error) {
	if !isAdmin(actor) {
		return nil, ordererrors.ErrForbidden()
	}
	item, err := uc.menu.GetItemByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ordererrors.ErrNotFound()
		}
		return nil, err
	}
	if item.Status == orderconstants.MenuItemStatusArchived {
		return nil, ordererrors.ErrMenuItemInvalidState()
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ordererrors.ErrInvalidInput("validation.required")
		}
		item.Name = name
	}
	if input.Price != nil {
		if *input.Price < 0 {
			return nil, ordererrors.ErrInvalidInput("validation.gt")
		}
		item.Price = *input.Price
	}
	if input.Available != nil {
		item.Available = *input.Available
	}
	if err := uc.menu.UpdateItem(ctx, item); err != nil {
		return nil, err
	}
	if err := recordMenuAudit(ctx, uc.audit, actor.AccountID, "menu_item.updated", "menu_item", item.ID.String(), nil); err != nil {
		return nil, err
	}
	return mapper.ToMenuItemOutput(item), nil
}
