package ports

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrInviteTokenNotFound reports that the short-lived plain invite token is no
// longer cached (for example after a Redis flush).
var ErrInviteTokenNotFound = errors.New("identity: account invite token not found")

// AccountInviteTokenStore keeps the plain invite token only in Redis so resend
// can reuse it without persisting the credential in Postgres.
type AccountInviteTokenStore interface {
	Save(ctx context.Context, inviteID uuid.UUID, token string, ttl time.Duration) error
	Get(ctx context.Context, inviteID uuid.UUID) (string, error)
	Delete(ctx context.Context, inviteID uuid.UUID) error
}
