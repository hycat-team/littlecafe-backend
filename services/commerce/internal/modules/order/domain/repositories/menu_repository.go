package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
)

// MenuFilter filters the admin menu item list.
type MenuFilter struct {
	Status          *constants.MenuItemStatus
	Limit           int
	CursorCreatedAt *time.Time
	CursorID        *uuid.UUID
}

// MenuRepository is the persistence port for menu items and overrides.
type MenuRepository interface {
	GetItemByID(ctx context.Context, id uuid.UUID) (*entities.MenuItem, error)
	ListItems(ctx context.Context, filter MenuFilter) ([]*entities.MenuItem, error)
	CreateItem(ctx context.Context, item *entities.MenuItem) error
	UpdateItem(ctx context.Context, item *entities.MenuItem) error

	ListOverrides(ctx context.Context, menuItemID, branchID uuid.UUID) ([]*entities.BranchMenuOverride, error)
	GetOverrideByID(ctx context.Context, id uuid.UUID) (*entities.BranchMenuOverride, error)
	CreateOverride(ctx context.Context, override *entities.BranchMenuOverride) error
	UpdateOverride(ctx context.Context, override *entities.BranchMenuOverride) error
	GetActiveOverride(ctx context.Context, menuItemID, branchID uuid.UUID, at time.Time) (*entities.BranchMenuOverride, error)
}
