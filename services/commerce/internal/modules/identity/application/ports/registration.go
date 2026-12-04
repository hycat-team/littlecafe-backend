package ports

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrRegistrationNotFound reports an expired or unknown pending registration.
var ErrRegistrationNotFound = errors.New("identity: registration not found")

// RegistrationData is the temporary Guardian registration payload stored until
// the email OTP is confirmed. It never becomes an account before confirmation.
type RegistrationData struct {
	RegistrationID    uuid.UUID `json:"registrationId"`
	Email             string    `json:"email"`
	PasswordHash      string    `json:"passwordHash"`
	DisplayName       string    `json:"displayName"`
	Phone             string    `json:"phone"`
	CreatedAt         time.Time `json:"createdAt"`
	OTPExpiresAt      time.Time `json:"otpExpiresAt"`
	ResendAvailableAt time.Time `json:"resendAvailableAt"`
}

// RegistrationStore persists pending registrations and the email index used by
// resend/confirm fallback. The registration id is stable across re-registering
// the same pending email.
type RegistrationStore interface {
	Save(ctx context.Context, data RegistrationData) error
	GetByID(ctx context.Context, registrationID uuid.UUID) (*RegistrationData, error)
	GetByEmail(ctx context.Context, email string) (*RegistrationData, error)
	Delete(ctx context.Context, registrationID uuid.UUID) error
}
