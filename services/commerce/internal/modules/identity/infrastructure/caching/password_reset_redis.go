package caching

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security/tokenutils"
	sharedcaching "github.com/hycat-team/littlecafe-backend/shared/infrastructure/caching"
)

const (
	resetTokenKeyPrefix  = "identity:reset_token:"
	defaultResetTokenTTL = 15 * time.Minute
)

type passwordResetRedisStore struct {
	cache sharedcaching.ICacheService
	ttl   time.Duration
}

// NewPasswordResetRedisStore builds the Redis-backed one-time reset-token store.
// A non-positive TTL falls back to fifteen minutes; the service config validates
// it before DI.
func NewPasswordResetRedisStore(cache sharedcaching.ICacheService, ttl time.Duration) ports.PasswordResetStore {
	if ttl <= 0 {
		ttl = defaultResetTokenTTL
	}
	return &passwordResetRedisStore{cache: cache, ttl: ttl}
}

func (s *passwordResetRedisStore) SaveToken(ctx context.Context, token string, accountID uuid.UUID) error {
	if token == "" {
		return fmt.Errorf("identity: reset token is empty")
	}
	return s.cache.SetRaw(ctx, resetTokenKey(token), accountID.String(), s.ttl)
}

func (s *passwordResetRedisStore) TakeToken(ctx context.Context, token string) (uuid.UUID, error) {
	if token == "" {
		return uuid.Nil, ports.ErrResetTokenNotFound
	}
	rawAccountID, err := s.cache.TakeRaw(ctx, resetTokenKey(token))
	if err != nil {
		if errors.Is(err, sharedcaching.ErrKeyNotFound) {
			return uuid.Nil, ports.ErrResetTokenNotFound
		}
		return uuid.Nil, err
	}
	accountID, err := uuid.Parse(rawAccountID)
	if err != nil {
		return uuid.Nil, ports.ErrResetTokenNotFound
	}
	return accountID, nil
}

func resetTokenKey(token string) string {
	return resetTokenKeyPrefix + tokenutils.Digest(token)
}

var _ ports.PasswordResetStore = (*passwordResetRedisStore)(nil)
