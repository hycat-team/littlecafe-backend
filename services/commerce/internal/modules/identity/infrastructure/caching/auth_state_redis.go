package caching

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	sharedcaching "github.com/hycat-team/littlecafe-backend/shared/infrastructure/caching"
)

const (
	authStateKeyPrefix  = "identity:auth_state:"
	defaultAuthStateTTL = time.Hour
)

type authStateRedisStore struct {
	cache sharedcaching.ICacheService
	ttl   time.Duration
}

// NewAuthStateRedis builds the Redis-backed account auth-state cache. A
// non-positive TTL falls back to one hour; the service config validates it
// before DI.
func NewAuthStateRedis(cache sharedcaching.ICacheService, ttl time.Duration) ports.AuthStateStore {
	if ttl <= 0 {
		ttl = defaultAuthStateTTL
	}
	return &authStateRedisStore{cache: cache, ttl: ttl}
}

func (s *authStateRedisStore) Get(ctx context.Context, accountID uuid.UUID) (*ports.AuthState, error) {
	var state ports.AuthState
	if err := s.cache.Get(ctx, authStateKey(accountID), &state); err != nil {
		if errors.Is(err, sharedcaching.ErrKeyNotFound) {
			return nil, ports.ErrAuthStateNotFound
		}
		return nil, err
	}
	return &state, nil
}

func (s *authStateRedisStore) Set(ctx context.Context, accountID uuid.UUID, state ports.AuthState) error {
	return s.cache.Set(ctx, authStateKey(accountID), state, s.ttl)
}

func (s *authStateRedisStore) Delete(ctx context.Context, accountID uuid.UUID) error {
	return s.cache.Del(ctx, authStateKey(accountID))
}

func authStateKey(accountID uuid.UUID) string {
	return authStateKeyPrefix + accountID.String()
}

var _ ports.AuthStateStore = (*authStateRedisStore)(nil)
