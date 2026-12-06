package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// RoleGrantFilter narrows the administrative role-grant list. Empty fields are
// ignored; ActiveOnly excludes revoked grants.
type RoleGrantFilter struct {
	AccountID  *uuid.UUID
	Role       roleslug.RoleSlug
	BranchID   *uuid.UUID
	ActiveOnly bool
}

// RoleGrantRepository persists role grants and answers active-grant and
// last-active-admin questions.
type RoleGrantRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entities.RoleGrant, error)
	// GetActiveByAccountRoleBranch resolves the active grant for the exact
	// account/role/branch triple. A nil branchID matches a branchless grant.
	GetActiveByAccountRoleBranch(ctx context.Context, accountID uuid.UUID, role roleslug.RoleSlug, branchID *uuid.UUID) (*entities.RoleGrant, error)
	ListActiveByAccount(ctx context.Context, accountID uuid.UUID) ([]*entities.RoleGrant, error)
	ListActiveByAccountIDs(ctx context.Context, accountIDs []uuid.UUID) ([]*entities.RoleGrant, error)
	// ListActiveByBranch returns every active grant at the branch, used when a
	// branch is disabled to invalidate the affected access tokens.
	ListActiveByBranch(ctx context.Context, branchID uuid.UUID) ([]*entities.RoleGrant, error)
	// ListByAccount returns every grant, including revoked history.
	ListByAccount(ctx context.Context, accountID uuid.UUID) ([]*entities.RoleGrant, error)
	ExistsActive(ctx context.Context, accountID uuid.UUID, role roleslug.RoleSlug, branchID *uuid.UUID) (bool, error)
	// CountActiveAdmins counts accounts that are ACTIVE and hold an active ADMIN
	// grant. When excludeAccountID is set, that account is not counted.
	CountActiveAdmins(ctx context.Context, excludeAccountID *uuid.UUID) (int64, error)
	Create(ctx context.Context, grant *entities.RoleGrant) error
	// Revoke marks an active grant revoked. It returns false when no active
	// grant matched the ID.
	Revoke(ctx context.Context, id uuid.UUID, revokedBy *uuid.UUID, revokedAt time.Time, reason *string) (bool, error)
	List(ctx context.Context, filter RoleGrantFilter, page AdminPageRequest) (*AdminPageResult[*entities.RoleGrant], error)
}
