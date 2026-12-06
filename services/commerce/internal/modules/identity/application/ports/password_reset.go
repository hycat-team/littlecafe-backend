package ports

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// ErrResetTokenNotFound reports an expired, unknown or already-used reset token.
var ErrResetTokenNotFound = errors.New("identity: reset token not found")

// PasswordResetStore persists one-time opaque password reset tokens. The key is
// the SHA-256 digest of the token; TakeToken consumes it atomically.
type PasswordResetStore interface {
	SaveToken(ctx context.Context, token string, accountID uuid.UUID) error
	TakeToken(ctx context.Context, token string) (uuid.UUID, error)
}
