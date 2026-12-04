package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// MenuItem is the published menu data needed to price an order.
type MenuItem struct {
	ID        uuid.UUID
	Name      string
	UnitPrice int64
	Available bool
}

// MenuReader reads published menu data from the Menu feature/contract.
// It MUST NOT be implemented by reading another service's database.
type MenuReader interface {
	GetItems(ctx context.Context, branchID uuid.UUID, itemIDs []uuid.UUID) ([]MenuItem, error)
	ValidatePickupSlot(ctx context.Context, branchID uuid.UUID, start, end time.Time) error
}
