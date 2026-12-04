package security

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	sharedauth "github.com/hycat-team/littlecafe-backend/shared/application/auth"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

// AuthStateChecker validates the token version and account status for Commerce.
// Redis is the fast path; Postgres is the authoritative fallback. A Redis
// failure does not fail the request while Postgres is reachable.
type AuthStateChecker struct {
	store    ports.AuthStateStore
	accounts domainrepositories.AccountRepository
}

// NewAuthStateChecker builds the Commerce auth-state checker.
func NewAuthStateChecker(store ports.AuthStateStore, accounts domainrepositories.AccountRepository) *AuthStateChecker {
	return &AuthStateChecker{store: store, accounts: accounts}
}

// Check compares the JWT version with the authoritative/cached account state.
func (c *AuthStateChecker) Check(ctx context.Context, accountID uuid.UUID, tokenVersion int64) error {
	state, err := c.store.Get(ctx, accountID)
	if err != nil && !errors.Is(err, ports.ErrAuthStateNotFound) {
		// Redis is unavailable; fall through to Postgres.
		state = nil
	}

	if state == nil {
		account, accountErr := c.accounts.GetByID(ctx, accountID)
		if accountErr != nil && account == nil {
			return apperror.NewServiceUnavailable(i18n.ErrorUpstreamUnavailable)
		}
		if account == nil {
			return apperror.ErrInvalidAccessToken()
		}
		state = &ports.AuthState{
			Version: account.TokenVersion,
			Status:  account.Status,
		}
		// Best effort: a failed cache write must not reject a valid request.
		_ = c.store.Set(ctx, accountID, *state)
	}

	if state.Version != tokenVersion {
		return apperror.ErrInvalidAccessToken()
	}
	if state.Status != constants.AccountStatusActive {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	return nil
}

var _ sharedauth.StateChecker = (*AuthStateChecker)(nil)
