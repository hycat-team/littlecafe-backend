package caching

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security/tokenutils"
	sharedcaching "github.com/hycat-team/littlecafe-backend/shared/infrastructure/caching"
)

const (
	guardianInviteKeyPrefix      = "identity:guardian_invite:"
	guardianInviteCooldownPrefix = "identity:guardian_invite_cooldown:"
)

type guardianInviteRedisStore struct {
	cache sharedcaching.ICacheService
}

// NewGuardianInviteRedisStore builds the Redis-backed one-time invite store.
func NewGuardianInviteRedisStore(cache sharedcaching.ICacheService) ports.GuardianInviteStore {
	return &guardianInviteRedisStore{cache: cache}
}

func (s *guardianInviteRedisStore) Save(ctx context.Context, code string, data ports.GuardianInviteData, ttl time.Duration) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return s.cache.SetRaw(ctx, guardianInviteKey(code), string(raw), ttl)
}

func (s *guardianInviteRedisStore) Take(ctx context.Context, code string) (*ports.GuardianInviteData, error) {
	raw, err := s.cache.TakeRaw(ctx, guardianInviteKey(code))
	if err != nil {
		if errors.Is(err, sharedcaching.ErrKeyNotFound) {
			return nil, ports.ErrGuardianInviteNotFound
		}
		return nil, err
	}
	var data ports.GuardianInviteData
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil, ports.ErrGuardianInviteNotFound
	}
	return &data, nil
}

func (s *guardianInviteRedisStore) InCooldown(ctx context.Context, childID uuid.UUID) (bool, error) {
	exists, err := s.cache.Exists(ctx, guardianInviteCooldownKey(childID))
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (s *guardianInviteRedisStore) StartCooldown(ctx context.Context, childID uuid.UUID, ttl time.Duration) error {
	return s.cache.SetRaw(ctx, guardianInviteCooldownKey(childID), "1", ttl)
}

func guardianInviteKey(code string) string {
	return guardianInviteKeyPrefix + tokenutils.Digest(code)
}

func guardianInviteCooldownKey(childID uuid.UUID) string {
	return guardianInviteCooldownPrefix + childID.String()
}

var _ ports.GuardianInviteStore = (*guardianInviteRedisStore)(nil)
