package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
)

// AccountInviteFilter narrows the administrative invite list. Empty fields are
// ignored.
type AccountInviteFilter struct {
	Status   constants.InviteStatus
	BranchID *uuid.UUID
	Email    string
	// Expired filters PENDING rows whose expires_at has passed. It replaces
	// Status when true because EXPIRED is derived, not persisted.
	Expired bool
}

// AccountInviteRepository persists Staff/Manager invitations. Expiry is derived
// from expires_at, not stored as a status.
type AccountInviteRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entities.AccountInvite, error)
	GetByTokenDigest(ctx context.Context, tokenDigest string) (*entities.AccountInvite, error)
	Create(ctx context.Context, invite *entities.AccountInvite) error
	// Accept moves a PENDING, unexpired invite to ACCEPTED. It returns false
	// when the invite is no longer acceptable.
	Accept(ctx context.Context, id uuid.UUID, acceptedBy uuid.UUID, acceptedAt time.Time) (bool, error)
	// Revoke moves a PENDING invite to REVOKED. It returns false when the invite
	// is not pending.
	Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) (bool, error)
	// Resend extends a PENDING, unexpired invite. It returns false when the
	// invite is not resendable.
	Resend(ctx context.Context, id uuid.UUID, now, expiresAt time.Time) (bool, error)
	List(ctx context.Context, filter AccountInviteFilter, page AdminPageRequest) (*AdminPageResult[*entities.AccountInvite], error)
}
