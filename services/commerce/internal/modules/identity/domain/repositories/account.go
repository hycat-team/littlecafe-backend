package repositories

import (
	"context"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// AccountFilter narrows the administrative account list. Empty fields are
// ignored; Role/BranchID match accounts with an active grant.
type AccountFilter struct {
	Email    string
	Status   constants.AccountStatus
	Role     roleslug.RoleSlug
	BranchID *uuid.UUID
}

// AccountRepository persists accounts and their security-relevant fields.
type AccountRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Account, error)
	GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*entities.Account, error)
	GetByEmail(ctx context.Context, email string) (*entities.Account, error)
	Create(ctx context.Context, account *entities.Account) error
	UpdateProfile(ctx context.Context, id uuid.UUID, displayName string, phone *string) error
	// UpdatePassword stores a new password hash and optionally bumps
	// token_version, returning the resulting version.
	UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string, bumpTokenVersion bool) (int64, error)
	// SetStatus changes ACTIVE/DISABLED and bumps token_version, returning the
	// new version.
	SetStatus(ctx context.Context, id uuid.UUID, status constants.AccountStatus) (int64, error)
	IncrementTokenVersion(ctx context.Context, id uuid.UUID) (int64, error)
	List(ctx context.Context, filter AccountFilter, page AdminPageRequest) (*AdminPageResult[*entities.Account], error)
}
