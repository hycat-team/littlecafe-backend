package caching

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
)

func TestAuthStateRedisGetSetDelete(t *testing.T) {
	ctx := context.Background()
	cache := newFakeCache()
	store := NewAuthStateRedis(cache, time.Hour)
	accountID := uuid.New()

	state := ports.AuthState{Version: 7, Status: constants.AccountStatusActive}
	if err := store.Set(ctx, accountID, state); err != nil {
		t.Fatalf("Set: %v", err)
	}

	entry, ok := cache.entry("identity:auth_state:" + accountID.String())
	if !ok {
		t.Fatal("auth state key was not written")
	}
	if entry.ttl != time.Hour {
		t.Fatalf("ttl = %v, want 1h", entry.ttl)
	}
	if entry.value != `{"ver":7,"status":"ACTIVE"}` {
		t.Fatalf("value = %q", entry.value)
	}

	got, err := store.Get(ctx, accountID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Version != 7 || got.Status != constants.AccountStatusActive {
		t.Fatalf("Get = %+v", got)
	}

	if err := store.Delete(ctx, accountID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if cache.has("identity:auth_state:" + accountID.String()) {
		t.Fatal("Delete must remove the auth state key")
	}
	if _, err := store.Get(ctx, accountID); !errors.Is(err, ports.ErrAuthStateNotFound) {
		t.Fatalf("Get after Delete = %v, want ErrAuthStateNotFound", err)
	}
}

func TestOTPRedisIssueAndMaxAttempts(t *testing.T) {
	ctx := context.Background()
	cache := newFakeCache()
	policy := ports.OTPPolicy{
		Length:         6,
		TTL:            15 * time.Minute,
		ResendCooldown: time.Minute,
		MaxAttempts:    3,
	}
	store := NewOTPRedisStore(cache, policy)
	registrationID := uuid.New()

	if err := store.Issue(ctx, ports.OTPPurposeRegistration, registrationID, "123456"); err != nil {
		t.Fatalf("Issue: %v", err)
	}

	codeKey := "identity:otp:reg:" + registrationID.String() + ":code"
	attemptsKey := "identity:otp:reg:" + registrationID.String() + ":attempts"
	cooldownKey := "identity:otp:reg:" + registrationID.String() + ":cooldown"

	entry, ok := cache.entry(codeKey)
	if !ok || entry.value != "123456" || entry.ttl != 15*time.Minute {
		t.Fatalf("code entry = %+v, ok=%v", entry, ok)
	}
	if cache.has(attemptsKey) {
		t.Fatal("Issue must reset the attempts key")
	}
	if entry, ok := cache.entry(cooldownKey); !ok || entry.ttl != time.Minute {
		t.Fatalf("cooldown entry = %+v, ok=%v", entry, ok)
	}
	if inCooldown, err := store.InCooldown(ctx, ports.OTPPurposeRegistration, registrationID); err != nil || !inCooldown {
		t.Fatalf("InCooldown = %v/%v, want true", inCooldown, err)
	}

	for want := 1; want <= 3; want++ {
		got, err := store.RecordFailure(ctx, ports.OTPPurposeRegistration, registrationID)
		if err != nil {
			t.Fatalf("RecordFailure %d: %v", want, err)
		}
		if got != want {
			t.Fatalf("RecordFailure = %d, want %d", got, want)
		}
	}
	if cache.has(codeKey) {
		t.Fatal("the code must be deleted after the maximum failed attempts")
	}
	if got, err := store.Attempts(ctx, ports.OTPPurposeRegistration, registrationID); err != nil || got != 3 {
		t.Fatalf("Attempts = %d/%v, want 3", got, err)
	}
	if _, err := store.GetCode(ctx, ports.OTPPurposeRegistration, registrationID); !errors.Is(err, ports.ErrOTPNotFound) {
		t.Fatalf("GetCode after exhaustion = %v, want ErrOTPNotFound", err)
	}

	if err := store.Issue(ctx, ports.OTPPurposeRegistration, registrationID, "654321"); err != nil {
		t.Fatalf("Issue after exhaustion: %v", err)
	}
	if got, err := store.Attempts(ctx, ports.OTPPurposeRegistration, registrationID); err != nil || got != 0 {
		t.Fatalf("Attempts after reissue = %d/%v, want 0", got, err)
	}
}

func TestOTPRedisPurposeKeysAndClear(t *testing.T) {
	ctx := context.Background()
	cache := newFakeCache()
	store := NewOTPRedisStore(cache, ports.OTPPolicy{
		TTL:            15 * time.Minute,
		ResendCooldown: time.Minute,
		MaxAttempts:    5,
	})
	accountID := uuid.New()

	if err := store.Issue(ctx, ports.OTPPurposePasswordReset, accountID, "111111"); err != nil {
		t.Fatalf("Issue reset: %v", err)
	}
	if !cache.has("identity:otp:reset:" + accountID.String() + ":code") {
		t.Fatal("reset OTP key missing")
	}
	if err := store.Issue(ctx, ports.OTPPurposeGoogleUnlink, accountID, "222222"); err != nil {
		t.Fatalf("Issue google unlink: %v", err)
	}
	if !cache.has("identity:otp:google_unlink:" + accountID.String() + ":code") {
		t.Fatal("google unlink OTP key missing")
	}

	if err := store.Clear(ctx, ports.OTPPurposePasswordReset, accountID); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	for _, key := range []string{
		"identity:otp:reset:" + accountID.String() + ":code",
		"identity:otp:reset:" + accountID.String() + ":attempts",
		"identity:otp:reset:" + accountID.String() + ":cooldown",
	} {
		if cache.has(key) {
			t.Fatalf("Clear left %s", key)
		}
	}
	if !cache.has("identity:otp:google_unlink:" + accountID.String() + ":code") {
		t.Fatal("Clear must not touch another OTP purpose")
	}

	if _, err := store.GetCode(ctx, ports.OTPPurpose("unknown"), accountID); err == nil {
		t.Fatal("unknown OTP purpose must fail")
	}
}

func TestRegistrationRedisSaveLookupDelete(t *testing.T) {
	ctx := context.Background()
	cache := newFakeCache()
	store := NewRegistrationRedisStore(cache, 15*time.Minute)
	otpStore := NewOTPRedisStore(cache, ports.OTPPolicy{
		TTL:            15 * time.Minute,
		ResendCooldown: time.Minute,
		MaxAttempts:    5,
	})
	registrationID := uuid.New()
	data := ports.RegistrationData{
		RegistrationID:    registrationID,
		Email:             "Parent@Example.COM",
		PasswordHash:      "argon2id-hash",
		DisplayName:       "Parent",
		Phone:             "0901234567",
		CreatedAt:         time.Now().UTC(),
		OTPExpiresAt:      time.Now().UTC().Add(15 * time.Minute),
		ResendAvailableAt: time.Now().UTC().Add(time.Minute),
	}

	if err := store.Save(ctx, data); err != nil {
		t.Fatalf("Save: %v", err)
	}
	entry, ok := cache.entry("identity:reg:" + registrationID.String())
	if !ok || entry.ttl != 15*time.Minute {
		t.Fatalf("registration entry = %+v, ok=%v", entry, ok)
	}
	if !strings.Contains(entry.value, `"email":"parent@example.com"`) {
		t.Fatalf("stored value = %q, want a normalized email", entry.value)
	}

	byID, err := store.GetByID(ctx, registrationID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if byID.Email != "parent@example.com" || byID.PasswordHash != "argon2id-hash" {
		t.Fatalf("GetByID = %+v", byID)
	}

	indexKey := registrationEmailKey("parent@example.com")
	if entry, ok := cache.entry(indexKey); !ok || entry.value != registrationID.String() || entry.ttl != 15*time.Minute {
		t.Fatalf("email index entry = %+v, ok=%v", entry, ok)
	}
	byEmail, err := store.GetByEmail(ctx, "PARENT@example.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if byEmail.RegistrationID != registrationID {
		t.Fatalf("GetByEmail = %+v", byEmail)
	}

	if err := otpStore.Issue(ctx, ports.OTPPurposeRegistration, registrationID, "123456"); err != nil {
		t.Fatalf("Issue OTP: %v", err)
	}
	if err := store.Delete(ctx, registrationID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	for _, key := range []string{
		"identity:reg:" + registrationID.String(),
		indexKey,
		"identity:otp:reg:" + registrationID.String() + ":code",
		"identity:otp:reg:" + registrationID.String() + ":attempts",
		"identity:otp:reg:" + registrationID.String() + ":cooldown",
	} {
		if cache.has(key) {
			t.Fatalf("Delete left %s", key)
		}
	}
	if _, err := store.GetByID(ctx, registrationID); !errors.Is(err, ports.ErrRegistrationNotFound) {
		t.Fatalf("GetByID after Delete = %v, want ErrRegistrationNotFound", err)
	}
	if _, err := store.GetByEmail(ctx, "parent@example.com"); !errors.Is(err, ports.ErrRegistrationNotFound) {
		t.Fatalf("GetByEmail after Delete = %v, want ErrRegistrationNotFound", err)
	}
}

func TestPasswordResetTokenIsOneTime(t *testing.T) {
	ctx := context.Background()
	cache := newFakeCache()
	store := NewPasswordResetRedisStore(cache, 15*time.Minute)
	accountID := uuid.New()
	token := "opaque-reset-token"

	if err := store.SaveToken(ctx, token, accountID); err != nil {
		t.Fatalf("SaveToken: %v", err)
	}
	key := resetTokenKey(token)
	entry, ok := cache.entry(key)
	if !ok || entry.value != accountID.String() || entry.ttl != 15*time.Minute {
		t.Fatalf("reset token entry = %+v, ok=%v", entry, ok)
	}

	gotID, err := store.TakeToken(ctx, token)
	if err != nil {
		t.Fatalf("TakeToken: %v", err)
	}
	if gotID != accountID {
		t.Fatalf("TakeToken = %s, want %s", gotID, accountID)
	}
	if cache.has(key) {
		t.Fatal("TakeToken must consume the key")
	}
	if _, err := store.TakeToken(ctx, token); !errors.Is(err, ports.ErrResetTokenNotFound) {
		t.Fatalf("second TakeToken = %v, want ErrResetTokenNotFound", err)
	}
	if err := store.SaveToken(ctx, "", accountID); err == nil {
		t.Fatal("SaveToken must reject an empty token")
	}
}
