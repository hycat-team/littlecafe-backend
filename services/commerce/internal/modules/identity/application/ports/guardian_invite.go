package ports

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrGuardianInviteNotFound reports an expired, unknown or already-used code.
var ErrGuardianInviteNotFound = errors.New("identity: guardian invite not found")

// GuardianInviteData is the short-lived payload bound to an invite code.
type GuardianInviteData struct {
	ChildID   uuid.UUID `json:"childId"`
	CreatedBy uuid.UUID `json:"createdBy"`
}

// GuardianInviteStore persists one-time Guardian invite codes in Redis. The key
// is the SHA-256 digest of the code; Take consumes it atomically.
type GuardianInviteStore interface {
	Save(ctx context.Context, code string, data GuardianInviteData, ttl time.Duration) error
	Take(ctx context.Context, code string) (*GuardianInviteData, error)
	// InCooldown reports whether the child currently has an active invite
	// cooldown; StartCooldown sets it after a code is issued.
	InCooldown(ctx context.Context, childID uuid.UUID) (bool, error)
	StartCooldown(ctx context.Context, childID uuid.UUID, ttl time.Duration) error
}
