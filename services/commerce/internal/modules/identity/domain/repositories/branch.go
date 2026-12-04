package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
)

// BranchFilter narrows the branch list. A nil Status returns every status;
// public callers pass ACTIVE and require admin scope to include disabled rows.
type BranchFilter struct {
	Status *constants.BranchStatus
}

// BranchRepository persists branches. The code is immutable after creation.
type BranchRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Branch, error)
	GetByCode(ctx context.Context, code string) (*entities.Branch, error)
	Create(ctx context.Context, branch *entities.Branch) error
	UpdateDetails(ctx context.Context, id uuid.UUID, name string, address, phone *string) error
	SetStatus(ctx context.Context, id uuid.UUID, status constants.BranchStatus, disabledAt *time.Time) error
	List(ctx context.Context, filter BranchFilter, page CursorPageRequest) (*CursorPageResult[*entities.Branch], error)
}
