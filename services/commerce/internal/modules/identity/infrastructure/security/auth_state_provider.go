package security

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/logger"

	"go.uber.org/zap"
)

// ErrAccountNotFound is returned when the authoritative account row is gone.
var ErrAccountNotFound = errors.New("identity: account not found")

// AuthStateProvider loads the auth state for the gateway. Redis is the fast
// path; PostgreSQL is authoritative. On a miss it also validates the value it
// just cached against a second primary read, so a concurrent invalidation
// cannot leave an old value behind for the long refresh-token TTL.
type AuthStateProvider struct {
	store    ports.AuthStateStore
	accounts domainrepositories.AccountRepository
	logger   logger.Interface
	group    singleflight.Group
}

func NewAuthStateProvider(store ports.AuthStateStore, accounts domainrepositories.AccountRepository, log logger.Interface) *AuthStateProvider {
	return &AuthStateProvider{store: store, accounts: accounts, logger: log}
}

// Load returns the current {ver,status}. It returns ErrAccountNotFound when
// the account does not exist.
func (p *AuthStateProvider) Load(ctx context.Context, accountID uuid.UUID) (*ports.AuthState, error) {
	state, err := p.store.Get(ctx, accountID)
	if err == nil {
		return state, nil
	}
	if !errors.Is(err, ports.ErrAuthStateNotFound) {
		p.logger.Warn("[AuthStateProvider] Redis auth-state read failed, falling back to DB",
			zap.String("accountId", accountID.String()), zap.Error(err))
	}

	value, err, _ := p.group.Do(accountID.String(), func() (any, error) {
		// Another request may have populated the cache while this one waited.
		if cached, getErr := p.store.Get(ctx, accountID); getErr == nil {
			return cached, nil
		}
		return p.loadFromDB(ctx, accountID)
	})
	if err != nil {
		return nil, err
	}
	state, _ = value.(*ports.AuthState)
	return state, nil
}

func (p *AuthStateProvider) loadFromDB(ctx context.Context, accountID uuid.UUID) (*ports.AuthState, error) {
	account, err := p.accounts.GetByID(ctx, accountID)
	if err != nil && account != nil {
		return nil, err
	}
	if account == nil {
		return nil, ErrAccountNotFound
	}
	state := &ports.AuthState{Version: account.TokenVersion, Status: account.Status}

	// Best effort: a failed cache write must not reject a valid request.
	if err := p.store.Set(ctx, accountID, *state); err != nil {
		p.logger.Warn("[AuthStateProvider] Failed to cache auth state",
			zap.String("accountId", accountID.String()), zap.Error(err))
		return state, nil
	}

	// validate-after-set: a mutation may have committed between the DB read and
	// the SET. If so, remove the value we just wrote and return the fresh row.
	latest, err := p.accounts.GetByID(ctx, accountID)
	if err != nil || latest == nil {
		_ = p.store.Delete(ctx, accountID)
		return state, nil
	}
	if latest.TokenVersion != state.Version || latest.Status != state.Status {
		_ = p.store.Delete(ctx, accountID)
		return &ports.AuthState{Version: latest.TokenVersion, Status: latest.Status}, nil
	}
	return state, nil
}

// Delete removes a cache entry. Exposed for the outbox handler.
func (p *AuthStateProvider) Delete(ctx context.Context, accountID uuid.UUID) error {
	return p.store.Delete(ctx, accountID)
}
