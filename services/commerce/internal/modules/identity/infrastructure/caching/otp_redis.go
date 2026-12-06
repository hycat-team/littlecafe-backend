package caching

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	sharedcaching "github.com/hycat-team/littlecafe-backend/shared/infrastructure/caching"
)

const (
	defaultOTPTTL            = 15 * time.Minute
	defaultOTPResendCooldown = time.Minute
	defaultOTPMaxAttempts    = 5
)

type otpRedisStore struct {
	cache       sharedcaching.ICacheService
	ttl         time.Duration
	cooldown    time.Duration
	maxAttempts int

	// Redis INCR is not exposed by ICacheService. This mutex keeps the
	// read-modify-write attempt counter correct inside one process; multiple
	// replicas still need a shared atomic primitive if the limit must be global.
	mu sync.Mutex
}

// NewOTPRedisStore builds the Redis-backed OTP store. Invalid policy values
// fall back to the documented defaults; the Identity config validates them
// before DI.
func NewOTPRedisStore(cache sharedcaching.ICacheService, policy ports.OTPPolicy) ports.OTPStore {
	if policy.TTL <= 0 {
		policy.TTL = defaultOTPTTL
	}
	if policy.ResendCooldown <= 0 {
		policy.ResendCooldown = defaultOTPResendCooldown
	}
	if policy.MaxAttempts <= 0 {
		policy.MaxAttempts = defaultOTPMaxAttempts
	}
	return &otpRedisStore{
		cache:       cache,
		ttl:         policy.TTL,
		cooldown:    policy.ResendCooldown,
		maxAttempts: policy.MaxAttempts,
	}
}

func (s *otpRedisStore) Issue(ctx context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID, code string) error {
	if !purpose.IsValid() {
		return fmt.Errorf("identity: unknown otp purpose %q", purpose)
	}
	if err := s.ResetAttempts(ctx, purpose, subjectID); err != nil {
		return err
	}
	if err := s.StartCooldown(ctx, purpose, subjectID); err != nil {
		return err
	}
	return s.cache.SetRaw(ctx, otpCodeKey(purpose, subjectID), code, s.ttl)
}

func (s *otpRedisStore) GetCode(ctx context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) (string, error) {
	if !purpose.IsValid() {
		return "", fmt.Errorf("identity: unknown otp purpose %q", purpose)
	}
	code, err := s.cache.GetRaw(ctx, otpCodeKey(purpose, subjectID))
	if err != nil {
		if errors.Is(err, sharedcaching.ErrKeyNotFound) {
			return "", ports.ErrOTPNotFound
		}
		return "", err
	}
	return code, nil
}

func (s *otpRedisStore) Clear(ctx context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) error {
	if !purpose.IsValid() {
		return fmt.Errorf("identity: unknown otp purpose %q", purpose)
	}
	return s.cache.Del(ctx,
		otpCodeKey(purpose, subjectID),
		otpAttemptsKey(purpose, subjectID),
		otpCooldownKey(purpose, subjectID),
	)
}

func (s *otpRedisStore) RecordFailure(ctx context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) (int, error) {
	if !purpose.IsValid() {
		return 0, fmt.Errorf("identity: unknown otp purpose %q", purpose)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	attempts, err := s.attemptsLocked(ctx, purpose, subjectID)
	if err != nil {
		return 0, err
	}
	attempts++
	if err := s.cache.SetRaw(ctx, otpAttemptsKey(purpose, subjectID), strconv.Itoa(attempts), s.ttl); err != nil {
		return 0, err
	}
	if attempts >= s.maxAttempts {
		if err := s.cache.Del(ctx, otpCodeKey(purpose, subjectID)); err != nil {
			return attempts, err
		}
	}
	return attempts, nil
}

func (s *otpRedisStore) Attempts(ctx context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) (int, error) {
	if !purpose.IsValid() {
		return 0, fmt.Errorf("identity: unknown otp purpose %q", purpose)
	}
	return s.attemptsLocked(ctx, purpose, subjectID)
}

func (s *otpRedisStore) ResetAttempts(ctx context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) error {
	if !purpose.IsValid() {
		return fmt.Errorf("identity: unknown otp purpose %q", purpose)
	}
	return s.cache.Del(ctx, otpAttemptsKey(purpose, subjectID))
}

func (s *otpRedisStore) StartCooldown(ctx context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) error {
	if !purpose.IsValid() {
		return fmt.Errorf("identity: unknown otp purpose %q", purpose)
	}
	return s.cache.SetRaw(ctx, otpCooldownKey(purpose, subjectID), "1", s.cooldown)
}

func (s *otpRedisStore) InCooldown(ctx context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) (bool, error) {
	if !purpose.IsValid() {
		return false, fmt.Errorf("identity: unknown otp purpose %q", purpose)
	}
	return s.cache.Exists(ctx, otpCooldownKey(purpose, subjectID))
}

func (s *otpRedisStore) attemptsLocked(ctx context.Context, purpose ports.OTPPurpose, subjectID uuid.UUID) (int, error) {
	raw, err := s.cache.GetRaw(ctx, otpAttemptsKey(purpose, subjectID))
	if err != nil {
		if errors.Is(err, sharedcaching.ErrKeyNotFound) {
			return 0, nil
		}
		return 0, err
	}
	attempts, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("identity: decode otp attempts: %w", err)
	}
	return attempts, nil
}

func otpCodeKey(purpose ports.OTPPurpose, subjectID uuid.UUID) string {
	return "identity:otp:" + string(purpose) + ":" + subjectID.String() + ":code"
}

func otpAttemptsKey(purpose ports.OTPPurpose, subjectID uuid.UUID) string {
	return "identity:otp:" + string(purpose) + ":" + subjectID.String() + ":attempts"
}

func otpCooldownKey(purpose ports.OTPPurpose, subjectID uuid.UUID) string {
	return "identity:otp:" + string(purpose) + ":" + subjectID.String() + ":cooldown"
}

var _ ports.OTPStore = (*otpRedisStore)(nil)
