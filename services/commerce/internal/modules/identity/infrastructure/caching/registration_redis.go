package caching

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	sharedcaching "github.com/hycat-team/littlecafe-backend/shared/infrastructure/caching"
)

const (
	registrationKeyPrefix  = "identity:reg:"
	registrationEmailIndex = "identity:reg:email:"
	defaultRegistrationTTL = 15 * time.Minute
)

type registrationRedisStore struct {
	cache sharedcaching.ICacheService
	ttl   time.Duration
}

// NewRegistrationRedisStore builds the Redis-backed pending-registration store.
// A non-positive TTL falls back to fifteen minutes; the service config validates
// it before DI.
func NewRegistrationRedisStore(cache sharedcaching.ICacheService, ttl time.Duration) ports.RegistrationStore {
	if ttl <= 0 {
		ttl = defaultRegistrationTTL
	}
	return &registrationRedisStore{cache: cache, ttl: ttl}
}

func (s *registrationRedisStore) Save(ctx context.Context, data ports.RegistrationData) error {
	data.Email = normalizeRegistrationEmail(data.Email)
	if err := s.cache.Set(ctx, registrationKey(data.RegistrationID), data, s.ttl); err != nil {
		return err
	}
	return s.cache.SetRaw(ctx, registrationEmailKey(data.Email), data.RegistrationID.String(), s.ttl)
}

func (s *registrationRedisStore) GetByID(ctx context.Context, registrationID uuid.UUID) (*ports.RegistrationData, error) {
	var data ports.RegistrationData
	if err := s.cache.Get(ctx, registrationKey(registrationID), &data); err != nil {
		if errors.Is(err, sharedcaching.ErrKeyNotFound) {
			return nil, ports.ErrRegistrationNotFound
		}
		return nil, err
	}
	return &data, nil
}

func (s *registrationRedisStore) GetByEmail(ctx context.Context, email string) (*ports.RegistrationData, error) {
	rawID, err := s.cache.GetRaw(ctx, registrationEmailKey(email))
	if err != nil {
		if errors.Is(err, sharedcaching.ErrKeyNotFound) {
			return nil, ports.ErrRegistrationNotFound
		}
		return nil, err
	}
	registrationID, err := uuid.Parse(rawID)
	if err != nil {
		return nil, ports.ErrRegistrationNotFound
	}
	return s.GetByID(ctx, registrationID)
}

func (s *registrationRedisStore) Delete(ctx context.Context, registrationID uuid.UUID) error {
	data, err := s.GetByID(ctx, registrationID)
	if err != nil && !errors.Is(err, ports.ErrRegistrationNotFound) {
		return err
	}

	keys := []string{
		registrationKey(registrationID),
		otpCodeKey(ports.OTPPurposeRegistration, registrationID),
		otpAttemptsKey(ports.OTPPurposeRegistration, registrationID),
		otpCooldownKey(ports.OTPPurposeRegistration, registrationID),
	}
	if data != nil {
		keys = append(keys, registrationEmailKey(data.Email))
	}
	return s.cache.Del(ctx, keys...)
}

func registrationKey(registrationID uuid.UUID) string {
	return registrationKeyPrefix + registrationID.String()
}

func registrationEmailKey(email string) string {
	sum := sha256.Sum256([]byte(normalizeRegistrationEmail(email)))
	return registrationEmailIndex + hex.EncodeToString(sum[:])
}

func normalizeRegistrationEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

var _ ports.RegistrationStore = (*registrationRedisStore)(nil)
