// Package handler maps the generated OpenAPI request models to the Identity
// application use cases. It writes the success envelope and the auth cookies;
// problem details are left to the shared global error handler.
package handler

import (
	"context"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
)

// RegisterUseCase is the registration slice consumed by the HTTP handler.
type RegisterUseCase interface {
	Register(ctx context.Context, req identitydto.RegisterRequest) (*identitydto.RegisterAccepted, error)
	ConfirmOTP(ctx context.Context, req identitydto.ConfirmRegistrationOTPRequest) (*identitydto.TokenResponse, error)
	ResendOTP(ctx context.Context, req identitydto.ResendRegistrationOTPRequest) (*identitydto.RegisterAccepted, error)
	Status(ctx context.Context, registrationID uuid.UUID) (*identitydto.RegistrationStatus, error)
}

// LoginUseCase is the password login slice.
type LoginUseCase interface {
	Login(ctx context.Context, req identitydto.LoginRequest) (*identitydto.TokenResponse, error)
}

// GoogleUseCase is the Google exchange/link/unlink slice.
type GoogleUseCase interface {
	Exchange(ctx context.Context, req identitydto.GoogleExchangeRequest) (*identitydto.TokenResponse, error)
	Link(ctx context.Context, accountID uuid.UUID, req identitydto.GoogleExchangeRequest) (*identitydto.AccountProfile, error)
	RequestUnlink(ctx context.Context, accountID uuid.UUID) error
	ConfirmUnlink(ctx context.Context, accountID uuid.UUID, req identitydto.GoogleUnlinkConfirmRequest) error
}

// MeUseCase is the self-service profile slice.
type MeUseCase interface {
	GetProfile(ctx context.Context, accountID uuid.UUID) (*identitydto.AccountProfile, error)
	UpdateProfile(ctx context.Context, accountID uuid.UUID, req identitydto.UpdateProfileRequest) (*identitydto.AccountProfile, error)
}

// Handler owns the US1 HTTP operations.
type Handler struct {
	register RegisterUseCase
	login    LoginUseCase
	google   GoogleUseCase
	me       MeUseCase
	cookies  *AuthCookieWriter
}

// NewHandler builds the US1 handler.
func NewHandler(register RegisterUseCase, login LoginUseCase, google GoogleUseCase, me MeUseCase, cookies *AuthCookieWriter) *Handler {
	return &Handler{register: register, login: login, google: google, me: me, cookies: cookies}
}
