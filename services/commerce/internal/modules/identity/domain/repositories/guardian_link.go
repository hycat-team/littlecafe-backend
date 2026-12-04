package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
)

// GuardianLinkRepository persists guardian-child links and resolves active
// ownership.
type GuardianLinkRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entities.GuardianLink, error)
	GetActiveByGuardianAndChild(ctx context.Context, guardianID, childID uuid.UUID) (*entities.GuardianLink, error)
	ExistsActive(ctx context.Context, guardianID, childID uuid.UUID) (bool, error)
	// ListByChild returns every link, including revoked history, for the child
	// detail view.
	ListByChild(ctx context.Context, childID uuid.UUID) ([]*entities.GuardianLink, error)
	ListActiveByChild(ctx context.Context, childID uuid.UUID) ([]*entities.GuardianLink, error)
	Create(ctx context.Context, link *entities.GuardianLink) error
	// Revoke marks an active link revoked. It returns false when no active link
	// matched the ID.
	Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) (bool, error)
}
