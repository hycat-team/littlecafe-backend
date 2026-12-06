package caching

import (
	"context"
	"time"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	sharedcaching "github.com/hycat-team/littlecafe-backend/shared/infrastructure/caching"
)

const cooldownKeyPrefix = "identity:cooldown:"

type cooldownRedisStore struct {
	cache sharedcaching.ICacheService
}

// NewCooldownRedisStore builds the shared cooldown store.
func NewCooldownRedisStore(cache sharedcaching.ICacheService) ports.CooldownStore {
	return &cooldownRedisStore{cache: cache}
}

func (s *cooldownRedisStore) InCooldown(ctx context.Context, key string) (bool, error) {
	return s.cache.Exists(ctx, cooldownKeyPrefix+key)
}

func (s *cooldownRedisStore) Start(ctx context.Context, key string, ttl time.Duration) error {
	return s.cache.SetRaw(ctx, cooldownKeyPrefix+key, "1", ttl)
}

var _ ports.CooldownStore = (*cooldownRedisStore)(nil)
