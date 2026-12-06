package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/infrastructure/db"
)

// MenuRepositoryImpl is the GORM implementation of MenuRepository.
type MenuRepositoryImpl struct {
	baseDB *gorm.DB
}

// NewMenuRepository builds a menu repository.
func NewMenuRepository(baseDB *gorm.DB) *MenuRepositoryImpl {
	return &MenuRepositoryImpl{baseDB: baseDB}
}

func (r *MenuRepositoryImpl) getDB(ctx context.Context) *gorm.DB {
	if tx := db.GetTx(ctx); tx != nil {
		return tx.WithContext(ctx)
	}
	return r.baseDB.WithContext(ctx)
}

func (r *MenuRepositoryImpl) GetItemByID(ctx context.Context, id uuid.UUID) (*entities.MenuItem, error) {
	var item entities.MenuItem
	if err := r.getDB(ctx).Where("id = ?", id).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *MenuRepositoryImpl) ListItems(ctx context.Context, filter repositories.MenuFilter) ([]*entities.MenuItem, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	query := r.getDB(ctx)
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.CursorCreatedAt != nil && filter.CursorID != nil {
		query = query.Where("(created_at, id) < (?, ?)", *filter.CursorCreatedAt, *filter.CursorID)
	}
	items := make([]*entities.MenuItem, 0)
	if err := query.Order("created_at DESC, id DESC").Limit(limit).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *MenuRepositoryImpl) CreateItem(ctx context.Context, item *entities.MenuItem) error {
	return r.getDB(ctx).Create(item).Error
}

func (r *MenuRepositoryImpl) UpdateItem(ctx context.Context, item *entities.MenuItem) error {
	return r.getDB(ctx).Save(item).Error
}

func (r *MenuRepositoryImpl) ListOverrides(ctx context.Context, menuItemID, branchID uuid.UUID) ([]*entities.BranchMenuOverride, error) {
	overrides := make([]*entities.BranchMenuOverride, 0)
	err := r.getDB(ctx).
		Where("menu_item_id = ? AND branch_id = ?", menuItemID, branchID).
		Order("effective_at DESC, id DESC").
		Find(&overrides).Error
	return overrides, err
}

func (r *MenuRepositoryImpl) GetOverrideByID(ctx context.Context, id uuid.UUID) (*entities.BranchMenuOverride, error) {
	var override entities.BranchMenuOverride
	if err := r.getDB(ctx).Where("id = ?", id).First(&override).Error; err != nil {
		return nil, err
	}
	return &override, nil
}

func (r *MenuRepositoryImpl) CreateOverride(ctx context.Context, override *entities.BranchMenuOverride) error {
	return r.getDB(ctx).Create(override).Error
}

func (r *MenuRepositoryImpl) UpdateOverride(ctx context.Context, override *entities.BranchMenuOverride) error {
	return r.getDB(ctx).Save(override).Error
}

func (r *MenuRepositoryImpl) GetActiveOverride(ctx context.Context, menuItemID, branchID uuid.UUID, at time.Time) (*entities.BranchMenuOverride, error) {
	var override entities.BranchMenuOverride
	err := r.getDB(ctx).
		Where("menu_item_id = ? AND branch_id = ? AND status = ? AND effective_at <= ? AND (superseded_at IS NULL OR superseded_at > ?)",
			menuItemID, branchID, "APPROVED", at, at).
		Order("effective_at DESC").
		First(&override).Error
	if err != nil {
		return nil, err
	}
	return &override, nil
}

var _ repositories.MenuRepository = (*MenuRepositoryImpl)(nil)
