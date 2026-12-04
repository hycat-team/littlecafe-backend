package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	sharedrepositories "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
)

// OrderFilter is the query filter for order lists.
//
// CursorCreatedAt/CursorID implement keyset pagination on
// (created_at DESC, id DESC).
type OrderFilter struct {
	BranchID        *uuid.UUID
	BranchIDs       []uuid.UUID
	AccountID       *uuid.UUID
	Status          *orderconstants.OrderStatus
	Limit           int
	CursorCreatedAt *time.Time
	CursorID        *uuid.UUID
}

// OrderRepository is the persistence port for the Order aggregate.
type OrderRepository interface {
	sharedrepositories.IGenericRepository[entities.Order, uuid.UUID]
	List(ctx context.Context, filter OrderFilter) ([]*entities.Order, error)
	UpdateStatusIfCurrent(
		ctx context.Context,
		id uuid.UUID,
		from orderconstants.OrderStatus,
		to orderconstants.OrderStatus,
		fields map[string]any,
	) (bool, error)
}
