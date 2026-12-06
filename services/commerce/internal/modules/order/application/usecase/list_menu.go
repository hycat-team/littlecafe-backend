package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	shareddto "github.com/hycat-team/littlecafe-backend/shared/application/dto"
)

// ListMenuUseCase returns the published menu with effective prices for a branch.
type ListMenuUseCase struct {
	menu     repositories.MenuRepository
	branches ports.BranchReader
}

// NewListMenuUseCase wires the public menu use case.
func NewListMenuUseCase(menu repositories.MenuRepository, branches ports.BranchReader) *ListMenuUseCase {
	return &ListMenuUseCase{menu: menu, branches: branches}
}

// Execute resolves effective prices for published, available items.
func (uc *ListMenuUseCase) Execute(ctx context.Context, input dto.ListMenuInput) (*dto.MenuPage, error) {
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
	filter := repositories.MenuFilter{Status: statusPtr(orderconstants.MenuItemStatusPublished), Limit: limit + 1}
	if input.Cursor != "" {
		createdAt, id, cursorErr := decodeMenuCursor(input.Cursor)
		if cursorErr != nil {
			return nil, ordererrors.ErrInvalidInput("validation.param.invalid")
		}
		filter.CursorCreatedAt = &createdAt
		filter.CursorID = &id
	}

	items, err := uc.menu.ListItems(ctx, filter)
	if err != nil {
		return nil, err
	}

	page := &dto.MenuPage{Items: make([]*dto.EffectiveMenuItemOutput, 0, len(items))}
	for _, item := range items {
		if !item.Available {
			continue
		}
		out := &dto.EffectiveMenuItemOutput{
			MenuItemID:     item.ID,
			Name:           item.Name,
			EffectivePrice: item.Price,
			PriceSource:    "GLOBAL",
			Available:      item.Available,
		}
		override, overrideErr := uc.menu.GetActiveOverride(ctx, item.ID, input.BranchID, time.Now())
		if overrideErr != nil && !errors.Is(overrideErr, gorm.ErrRecordNotFound) {
			return nil, overrideErr
		}
		if override != nil {
			out.EffectivePrice = override.Price
			out.PriceSource = "OVERRIDE"
		}
		page.Items = append(page.Items, out)
	}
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

func statusPtr(status orderconstants.MenuItemStatus) *orderconstants.MenuItemStatus {
	return &status
}

func encodeMenuCursor(createdAt time.Time, id uuid.UUID) string {
	return shareddto.EncodeCursor(createdAt.UTC().Format(time.RFC3339Nano) + "|" + id.String())
}

func decodeMenuCursor(cursor string) (time.Time, uuid.UUID, error) {
	raw, err := shareddto.DecodeCursor(cursor)
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	parts := strings.SplitN(raw, "|", 2)
	if len(parts) != 2 {
		return time.Time{}, uuid.Nil, ordererrors.ErrInvalidInput("validation.param.invalid")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	return createdAt, id, nil
}
