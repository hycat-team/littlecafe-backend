package usecase

import (
	"context"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/mapper"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
)

// ListMenuItemsUseCase lists all menu items for Admin.
type ListMenuItemsUseCase struct {
	menu repositories.MenuRepository
}

func NewListMenuItemsUseCase(menu repositories.MenuRepository) *ListMenuItemsUseCase {
	return &ListMenuItemsUseCase{menu: menu}
}

func (uc *ListMenuItemsUseCase) Execute(ctx context.Context, actor dto.Actor, input dto.ListMenuItemsInput) (*dto.MenuItemPage, error) {
	if !isAdmin(actor) {
		return nil, ordererrors.ErrForbidden()
	}
	limit := input.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	filter := repositories.MenuFilter{Status: input.Status, Limit: limit + 1}
	if input.Cursor != "" {
		createdAt, id, err := decodeMenuCursor(input.Cursor)
		if err != nil {
			return nil, ordererrors.ErrInvalidInput("validation.param.invalid")
		}
		filter.CursorCreatedAt = &createdAt
		filter.CursorID = &id
	}
	items, err := uc.menu.ListItems(ctx, filter)
	if err != nil {
		return nil, err
	}
	page := &dto.MenuItemPage{Items: mapper.ToMenuItemOutputs(items)}
	if len(page.Items) > limit {
		page.HasMore = true
		page.Items = page.Items[:limit]
	}
	if page.HasMore && len(page.Items) > 0 {
		last := items[len(page.Items)-1]
		page.NextCursor = encodeMenuCursor(last.CreatedAt, last.ID)
	}
	return page, nil
}
