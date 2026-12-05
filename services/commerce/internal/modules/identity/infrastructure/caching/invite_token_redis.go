package caching

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	sharedcaching "github.com/hycat-team/littlecafe-backend/shared/infrastructure/caching"
)

const inviteTokenKeyPrefix = "identity:account_invite_token:"

type inviteTokenRedisStore struct {
	cache sharedcaching.ICacheService
}

// NewInviteTokenRedisStore builds the short-lived plain-token cache.
func NewInviteTokenRedisStore(cache sharedcaching.ICacheService) ports.AccountInviteTokenStore {
	return &inviteTokenRedisStore{cache: cache}
}

func (s *inviteTokenRedisStore) Save(ctx context.Context, inviteID uuid.UUID, token string, ttl time.Duration) error {
	return s.cache.SetRaw(ctx, inviteTokenKeyPrefix+inviteID.String(), token, ttl)
}

func (s *inviteTokenRedisStore) Get(ctx context.Context, inviteID uuid.UUID) (string, error) {
	raw, err := s.cache.GetRaw(ctx, inviteTokenKeyPrefix+inviteID.String())
	if err != nil {
		if errors.Is(err, sharedcaching.ErrKeyNotFound) {
			return "", ports.ErrInviteTokenNotFound
		}
		return "", err
	}
	return raw, nil
}

func (s *inviteTokenRedisStore) Delete(ctx context.Context, inviteID uuid.UUID) error {
	return s.cache.Del(ctx, inviteTokenKeyPrefix+inviteID.String())
}

var _ ports.AccountInviteTokenStore = (*inviteTokenRedisStore)(nil)
