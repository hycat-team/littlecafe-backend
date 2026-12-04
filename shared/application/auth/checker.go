// Package auth defines the cross-service authorization state port used by the
// HTTP auth middleware. Implementations may use a shared cache, a database or a
// gRPC read fallback without coupling the middleware to a service.
package auth

import (
	"context"

	"github.com/google/uuid"
)

// StateChecker validates the token version and account status for an
// authenticated access token. A non-nil error must already be a client-safe
// apperror.
type StateChecker interface {
	Check(ctx context.Context, accountID uuid.UUID, tokenVersion int64) error
}
