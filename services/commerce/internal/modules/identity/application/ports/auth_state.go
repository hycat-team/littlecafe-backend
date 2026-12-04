package ports

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
)

// ErrAuthStateNotFound reports an auth-state cache miss. Callers load the
// authoritative account row and populate the cache.
var ErrAuthStateNotFound = errors.New("identity: auth state not found")

// AuthState is the cached authorization state of an account. It mirrors
// accounts.token_version and accounts.status so request middleware can validate
// a token without reading Postgres on every request.
type AuthState struct {
	Version int64                   `json:"ver"`
	Status  constants.AccountStatus `json:"status"`
}

// AuthStateStore caches account authorization state in Redis. The database stays
// authoritative; a miss must fall back to the account repository.
type AuthStateStore interface {
	Get(ctx context.Context, accountID uuid.UUID) (*AuthState, error)
	Set(ctx context.Context, accountID uuid.UUID, state AuthState) error
	Delete(ctx context.Context, accountID uuid.UUID) error
}
