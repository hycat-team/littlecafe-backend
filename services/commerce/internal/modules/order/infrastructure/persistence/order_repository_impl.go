package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	sharedrepositories "github.com/hycat-team/littlecafe-backend/shared/infrastructure/repositories"
)

// OrderRepositoryImpl is the GORM implementation of OrderRepository.
type OrderRepositoryImpl struct {
	*sharedrepositories.GenericRepository[entities.Order, uuid.UUID]
}

// NewOrderRepository builds an order repository with its lines preloaded.
func NewOrderRepository(db *gorm.DB) *OrderRepositoryImpl {
	return &OrderRepositoryImpl{
		GenericRepository: sharedrepositories.NewGenericRepository[entities.Order, uuid.UUID](db, "Lines"),
	}
}

// List returns orders using keyset pagination on (created_at DESC, id DESC).
func (r *OrderRepositoryImpl) List(ctx context.Context, filter repositories.OrderFilter) ([]*entities.Order, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	query := r.GetQueryWithPreload(ctx)
	if filter.BranchID != nil {
		query = query.Where("branch_id = ?", *filter.BranchID)
	}
	if len(filter.BranchIDs) > 0 {
		query = query.Where("branch_id IN ?", filter.BranchIDs)
	}
	if filter.AccountID != nil {
		query = query.Where("account_id = ?", *filter.AccountID)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.CursorCreatedAt != nil && filter.CursorID != nil {
		query = query.Where("(created_at, id) < (?, ?)", *filter.CursorCreatedAt, *filter.CursorID)
	}

	orders := make([]*entities.Order, 0)
	if err := query.Order("created_at DESC, id DESC").Limit(limit).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

// UpdateStatusIfCurrent atomically changes status only when the current status
// still matches from. It returns false when no row matched.
func (r *OrderRepositoryImpl) UpdateStatusIfCurrent(
	ctx context.Context,
	id uuid.UUID,
	from orderconstants.OrderStatus,
	to orderconstants.OrderStatus,
	fields map[string]any,
) (bool, error) {
	if fields == nil {
		fields = make(map[string]any, 2)
	}
	fields["status"] = to
	fields["updated_at"] = time.Now()

	result := r.GetDB(ctx).Model(&entities.Order{}).
		Where("id = ? AND status = ?", id, from).
		Updates(fields)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

var _ repositories.OrderRepository = (*OrderRepositoryImpl)(nil)
