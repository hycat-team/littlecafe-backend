package ports

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrOTPNotFound reports that no live OTP exists for the subject.
var ErrOTPNotFound = errors.New("identity: otp not found")

// OTPPurpose selects the Redis key namespace for an OTP flow.
type OTPPurpose string

const (
	OTPPurposeRegistration  OTPPurpose = "reg"
	OTPPurposePasswordReset OTPPurpose = "reset"
	OTPPurposeGoogleUnlink  OTPPurpose = "google_unlink"
)

// IsValid reports whether the purpose is one of the planned OTP flows.
func (p OTPPurpose) IsValid() bool {
	switch p {
	case OTPPurposeRegistration, OTPPurposePasswordReset, OTPPurposeGoogleUnlink:
		return true
	default:
		return false
	}
}

// OTPPolicy is the shared OTP rule from the Identity config.
type OTPPolicy struct {
	Length         int
	TTL            time.Duration
	ResendCooldown time.Duration
	MaxAttempts    int
}

// OTPStore persists OTP codes, failed-attempt counters and resend cooldowns in
// Redis. Issue starts a fresh OTP (new code, attempts reset, cooldown set);
// RecordFailure invalidates the code once MaxAttempts is reached.
type OTPStore interface {
	Issue(ctx context.Context, purpose OTPPurpose, subjectID uuid.UUID, code string) error
	GetCode(ctx context.Context, purpose OTPPurpose, subjectID uuid.UUID) (string, error)
	Clear(ctx context.Context, purpose OTPPurpose, subjectID uuid.UUID) error
	RecordFailure(ctx context.Context, purpose OTPPurpose, subjectID uuid.UUID) (int, error)
	Attempts(ctx context.Context, purpose OTPPurpose, subjectID uuid.UUID) (int, error)
	StartCooldown(ctx context.Context, purpose OTPPurpose, subjectID uuid.UUID) error
	InCooldown(ctx context.Context, purpose OTPPurpose, subjectID uuid.UUID) (bool, error)
}
