// Package dto holds the Identity application-layer request and response
// payloads. They mirror contracts/http.md and stay independent from the
// generated OpenAPI types so the application layer has no transport import.
package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// RegistrationStatusPathPrefix is the GET-by-id route of a pending
// registration; POST /auth/register returns it in the Location header.
const RegistrationStatusPathPrefix = "/api/v1/identity/auth/registrations/"

// RegisterRequest is the Guardian self-registration payload. The email is
// normalized to lower case before it reaches the use case.
type RegisterRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
	Phone       string `json:"phone"`
}

// LoginRequest is the email/password login payload. The email is normalized to
// lower case before it reaches the use case.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RegisterAccepted is the 202 body returned by register and resend. It never
// carries an account or a session.
type RegisterAccepted struct {
	RegistrationID           uuid.UUID `json:"registrationId"`
	MaskedEmail              string    `json:"maskedEmail"`
	OTPExpiresInSeconds      int       `json:"otpExpiresInSeconds"`
	ResendAvailableInSeconds int       `json:"resendAvailableInSeconds"`
}

// Location returns the status resource URL for the Location header.
func (r RegisterAccepted) Location() string {
	return RegistrationStatusPathPrefix + r.RegistrationID.String()
}

// RegistrationState is the derived state of a pending registration.
type RegistrationState string

const (
	RegistrationStatePending RegistrationState = "PENDING"
	RegistrationStateExpired RegistrationState = "EXPIRED"
)

// RegistrationStatus is the public status resource of a pending registration.
type RegistrationStatus struct {
	RegistrationID           uuid.UUID         `json:"registrationId"`
	Status                   RegistrationState `json:"status"`
	MaskedEmail              string            `json:"maskedEmail"`
	OTPExpiresInSeconds      int               `json:"otpExpiresInSeconds"`
	ResendAvailableInSeconds int               `json:"resendAvailableInSeconds"`
}

// ConfirmRegistrationOTPRequest accepts either the registration id or the
// email; the registration id is preferred.
type ConfirmRegistrationOTPRequest struct {
	RegistrationID *uuid.UUID `json:"registrationId,omitempty"`
	Email          *string    `json:"email,omitempty"`
	OTPCode        string     `json:"otpCode"`
}

// ResendRegistrationOTPRequest accepts either the registration id or the
// email; the registration id is preferred and a stale id falls back to email.
type ResendRegistrationOTPRequest struct {
	RegistrationID *uuid.UUID `json:"registrationId,omitempty"`
	Email          *string    `json:"email,omitempty"`
}

// TokenResponse is the auto-login session returned after a successful OTP
// confirmation. The BFF keeps both tokens server-side.
type TokenResponse struct {
	AccessToken                  string       `json:"accessToken"`
	RefreshToken                 string       `json:"refreshToken"`
	TokenType                    string       `json:"tokenType"`
	AccessTokenExpiresInSeconds  int          `json:"accessTokenExpiresInSeconds"`
	RefreshTokenExpiresInSeconds int          `json:"refreshTokenExpiresInSeconds"`
	Account                      TokenAccount `json:"account"`
}

// TokenAccount is the minimal account snapshot embedded in a token response.
type TokenAccount struct {
	ID          uuid.UUID     `json:"id"`
	Email       string        `json:"email"`
	DisplayName string        `json:"displayName"`
	Phone       *string       `json:"phone"`
	Roles       []AccountRole `json:"roles"`
}

// AccountRole is one active role claim. BranchID is set only for STAFF and
// MANAGER grants.
type AccountRole struct {
	Role       roleslug.RoleSlug `json:"role"`
	BranchID   *uuid.UUID        `json:"branchId,omitempty"`
	BranchName *string           `json:"branchName,omitempty"`
}

// AccountProfile is the self-service account profile returned by the me
// endpoints. Email is immutable in this feature.
type AccountProfile struct {
	ID          uuid.UUID               `json:"id"`
	Email       string                  `json:"email"`
	DisplayName string                  `json:"displayName"`
	Phone       *string                 `json:"phone"`
	Status      constants.AccountStatus `json:"status"`
	Roles       []AccountRole           `json:"roles"`
	CreatedAt   time.Time               `json:"createdAt"`
	UpdatedAt   time.Time               `json:"updatedAt"`
}

// UpdateProfileRequest patches the mutable profile fields. A nil field keeps
// the current value; email is not part of the payload.
type UpdateProfileRequest struct {
	DisplayName *string `json:"displayName,omitempty"`
	Phone       *string `json:"phone,omitempty"`
}

// GoogleExchangeRequest is the BFF code-exchange payload for login and link.
type GoogleExchangeRequest struct {
	Code         string `json:"code"`
	RedirectURI  string `json:"redirectUri"`
	CodeVerifier string `json:"codeVerifier"`
}

// GoogleUnlinkConfirmRequest confirms a Google unlink OTP.
type GoogleUnlinkConfirmRequest struct {
	OTPCode string `json:"otpCode"`
}
