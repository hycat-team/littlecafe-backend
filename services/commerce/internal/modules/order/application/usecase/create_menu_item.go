package usecase

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/mapper"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
)

// CreateMenuItemUseCase creates a draft global menu item.
type CreateMenuItemUseCase struct {
	menu  repositories.MenuRepository
	audit audit.Recorder
}

func NewCreateMenuItemUseCase(menu repositories.MenuRepository, recorder audit.Recorder) *CreateMenuItemUseCase {
	return &CreateMenuItemUseCase{menu: menu, audit: recorder}
}

func (uc *CreateMenuItemUseCase) Execute(ctx context.Context, actor dto.Actor, input dto.CreateMenuItemInput) (*dto.MenuItemOutput, error) {
	if !isAdmin(actor) {
		return nil, ordererrors.ErrForbidden()
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || input.Price < 0 {
		return nil, ordererrors.ErrInvalidInput("validation.required")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	available := true
	if input.Available != nil {
		available = *input.Available
	}
	item := &entities.MenuItem{
		Name:      name,
		Price:     input.Price,
		Status:    orderconstants.MenuItemStatusDraft,
		Available: available,
	}
	item.ID = id
	if err := uc.menu.CreateItem(ctx, item); err != nil {
		return nil, err
	}
	if err := recordMenuAudit(ctx, uc.audit, actor.AccountID, "menu_item.created", "menu_item", item.ID.String(), map[string]any{
		"price": item.Price,
	}); err != nil {
		return nil, err
	}
	return mapper.ToMenuItemOutput(item), nil
}
