package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
)

// RefreshSessionRepository persists opaque refresh sessions and their families.
type RefreshSessionRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entities.RefreshSession, error)
	// GetByTokenDigest returns the row even when rotated or revoked so reuse
	// detection can revoke the family.
	GetByTokenDigest(ctx context.Context, tokenDigest string) (*entities.RefreshSession, error)
	// GetActiveByTokenDigest matches only rotated_at NULL, revoked_at NULL and
	// expires_at in the future.
	GetActiveByTokenDigest(ctx context.Context, tokenDigest string, now time.Time) (*entities.RefreshSession, error)
	Create(ctx context.Context, session *entities.RefreshSession) error
	// Rotate marks an active session rotated. It returns false when another
	// request already rotated, revoked or expired the row.
	Rotate(ctx context.Context, id uuid.UUID, rotatedAt time.Time) (bool, error)
	Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) error
	// RevokeFamily revokes every still-active session in the family and returns
	// the number of rows changed.
	RevokeFamily(ctx context.Context, familyID uuid.UUID, revokedAt time.Time) (int64, error)
	// RevokeAllByAccount revokes every still-active session of the account and
	// returns the number of rows changed.
	RevokeAllByAccount(ctx context.Context, accountID uuid.UUID, revokedAt time.Time) (int64, error)
}
