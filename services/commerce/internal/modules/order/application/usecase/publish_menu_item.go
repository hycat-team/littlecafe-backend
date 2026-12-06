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

// PublishMenuItemUseCase moves a menu item to PUBLISHED.
type PublishMenuItemUseCase struct {
	menu  repositories.MenuRepository
	audit audit.Recorder
}

func NewPublishMenuItemUseCase(menu repositories.MenuRepository, recorder audit.Recorder) *PublishMenuItemUseCase {
	return &PublishMenuItemUseCase{menu: menu, audit: recorder}
}

func (uc *PublishMenuItemUseCase) Execute(ctx context.Context, actor dto.Actor, id uuid.UUID) (*dto.MenuItemOutput, error) {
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
	if !item.Status.CanPublish() {
		return nil, ordererrors.ErrMenuItemInvalidState()
	}
	now := time.Now()
	item.Status = orderconstants.MenuItemStatusPublished
	item.PublishedAt = &now
	if err := uc.menu.UpdateItem(ctx, item); err != nil {
		return nil, err
	}
	if err := recordMenuAudit(ctx, uc.audit, actor.AccountID, "menu_item.published", "menu_item", item.ID.String(), nil); err != nil {
		return nil, err
	}
	return mapper.ToMenuItemOutput(item), nil
}
