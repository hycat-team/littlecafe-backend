package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/locales"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

func TestMain(m *testing.M) {
	locales.MustRegisterDefault()
	os.Exit(m.Run())
}

type fakeRegisterUseCase struct {
	registerFn func(context.Context, identitydto.RegisterRequest) (*identitydto.RegisterAccepted, error)
	confirmFn  func(context.Context, identitydto.ConfirmRegistrationOTPRequest) (*identitydto.TokenResponse, error)
	resendFn   func(context.Context, identitydto.ResendRegistrationOTPRequest) (*identitydto.RegisterAccepted, error)
	statusFn   func(context.Context, uuid.UUID) (*identitydto.RegistrationStatus, error)
}

func (f fakeRegisterUseCase) Register(ctx context.Context, req identitydto.RegisterRequest) (*identitydto.RegisterAccepted, error) {
	return f.registerFn(ctx, req)
}

func (f fakeRegisterUseCase) ConfirmOTP(ctx context.Context, req identitydto.ConfirmRegistrationOTPRequest) (*identitydto.TokenResponse, error) {
	return f.confirmFn(ctx, req)
}

func (f fakeRegisterUseCase) ResendOTP(ctx context.Context, req identitydto.ResendRegistrationOTPRequest) (*identitydto.RegisterAccepted, error) {
	return f.resendFn(ctx, req)
}

func (f fakeRegisterUseCase) Status(ctx context.Context, registrationID uuid.UUID) (*identitydto.RegistrationStatus, error) {
	return f.statusFn(ctx, registrationID)
}

type fakeLoginUseCase struct {
	loginFn func(context.Context, identitydto.LoginRequest) (*identitydto.TokenResponse, error)
}

func (f fakeLoginUseCase) Login(ctx context.Context, req identitydto.LoginRequest) (*identitydto.TokenResponse, error) {
	return f.loginFn(ctx, req)
}

type fakeGoogleUseCase struct {
	exchangeFn func(context.Context, identitydto.GoogleExchangeRequest) (*identitydto.TokenResponse, error)
	linkFn     func(context.Context, uuid.UUID, identitydto.GoogleExchangeRequest) (*identitydto.AccountProfile, error)
	unlinkFn   func(context.Context, uuid.UUID) error
	confirmFn  func(context.Context, uuid.UUID, identitydto.GoogleUnlinkConfirmRequest) error
}

func (f fakeGoogleUseCase) Exchange(ctx context.Context, req identitydto.GoogleExchangeRequest) (*identitydto.TokenResponse, error) {
	return f.exchangeFn(ctx, req)
}

func (f fakeGoogleUseCase) Link(ctx context.Context, accountID uuid.UUID, req identitydto.GoogleExchangeRequest) (*identitydto.AccountProfile, error) {
	return f.linkFn(ctx, accountID, req)
}

func (f fakeGoogleUseCase) RequestUnlink(ctx context.Context, accountID uuid.UUID) error {
	if f.unlinkFn != nil {
		return f.unlinkFn(ctx, accountID)
	}
	return nil
}

func (f fakeGoogleUseCase) ConfirmUnlink(ctx context.Context, accountID uuid.UUID, req identitydto.GoogleUnlinkConfirmRequest) error {
	if f.confirmFn != nil {
		return f.confirmFn(ctx, accountID, req)
	}
	return nil
}

type fakeMeUseCase struct {
	getFn    func(context.Context, uuid.UUID) (*identitydto.AccountProfile, error)
	updateFn func(context.Context, uuid.UUID, identitydto.UpdateProfileRequest) (*identitydto.AccountProfile, error)
}

func (f fakeMeUseCase) GetProfile(ctx context.Context, accountID uuid.UUID) (*identitydto.AccountProfile, error) {
	return f.getFn(ctx, accountID)
}

func (f fakeMeUseCase) UpdateProfile(ctx context.Context, accountID uuid.UUID, req identitydto.UpdateProfileRequest) (*identitydto.AccountProfile, error) {
	return f.updateFn(ctx, accountID, req)
}

func testErrorHandler(c *gin.Context) {
	c.Next()
	if len(c.Errors) == 0 {
		return
	}
	appErr := apperror.From(c.Errors.Last().Err)
	if appErr == nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.JSON(appErr.Status, appErr)
}

func newTestHandler(register RegisterUseCase) (*Handler, *gin.Engine) {
	return newFullTestHandler(register, nil, nil, nil)
}

func newFullTestHandler(register RegisterUseCase, login LoginUseCase, google GoogleUseCase, me MeUseCase) (*Handler, *gin.Engine) {
	engine := gin.New()
	engine.Use(testErrorHandler)
	cookies := NewAuthCookieWriter(commerceconfig.IdentityCookie{
		AccessName:  "access_token",
		RefreshName: "refresh_token",
		RefreshPath: "/api/v1/identity/auth",
	})
	return NewHandler(register, login, google, me, cookies), engine
}

func testTokenResponse() identitydto.TokenResponse {
	return identitydto.TokenResponse{
		AccessToken:                  "access",
		RefreshToken:                 "refresh",
		TokenType:                    "Bearer",
		AccessTokenExpiresInSeconds:  900,
		RefreshTokenExpiresInSeconds: 3600,
		Account: identitydto.TokenAccount{
			ID:          uuid.MustParse("0192f3b0-6f4b-7c3a-9d2e-4b1a2c3d4e5f"),
			Email:       "guardian@example.com",
			DisplayName: "Guardian",
			Roles:       []identitydto.AccountRole{{Role: roleslug.Guardian}},
		},
	}
}

func testAccountProfile(accountID uuid.UUID) identitydto.AccountProfile {
	return identitydto.AccountProfile{
		ID:          accountID,
		Email:       "guardian@example.com",
		DisplayName: "Guardian",
		Status:      constants.AccountStatusActive,
		Roles:       []identitydto.AccountRole{{Role: roleslug.Guardian}},
		CreatedAt:   time.Unix(0, 0).UTC(),
		UpdatedAt:   time.Unix(1, 0).UTC(),
	}
}

func withAccount(accountID uuid.UUID, handler gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(contextutils.CtxUserId, accountID)
		handler(c)
	}
}

func serveJSON(t *testing.T, engine *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestRegisterGuardianReturnsLocation(t *testing.T) {
	registrationID := uuid.MustParse("0192f3b0-6f4b-7c3a-9d2e-4b1a2c3d4e5f")
	fake := fakeRegisterUseCase{
		registerFn: func(_ context.Context, req identitydto.RegisterRequest) (*identitydto.RegisterAccepted, error) {
			if req.Email != "guardian@example.com" || req.DisplayName != "Guardian" {
				t.Fatalf("request = %+v", req)
			}
			return &identitydto.RegisterAccepted{
				RegistrationID:           registrationID,
				MaskedEmail:              "g***@example.com",
				OTPExpiresInSeconds:      900,
				ResendAvailableInSeconds: 60,
			}, nil
		},
	}
	h, engine := newTestHandler(fake)
	engine.POST("/api/v1/identity/auth/register", presentation.WrapHandler(h.RegisterGuardian))

	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/register",
		`{"email":"guardian@example.com","password":"Secret1!","displayName":"Guardian","phone":"+84901234567"}`)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	wantLocation := "/api/v1/identity/auth/registrations/" + registrationID.String()
	if got := rec.Header().Get("Location"); got != wantLocation {
		t.Fatalf("Location = %q, want %q", got, wantLocation)
	}
	var body struct {
		Data openapi.RegisterAccepted `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Data.RegistrationId != registrationID {
		t.Fatalf("registrationId = %s", body.Data.RegistrationId)
	}
}

func TestRegisterGuardianRejectsInvalidEmailBeforeUseCase(t *testing.T) {
	h, engine := newTestHandler(fakeRegisterUseCase{
		registerFn: func(context.Context, identitydto.RegisterRequest) (*identitydto.RegisterAccepted, error) {
			t.Fatal("use case must not run for an invalid body")
			return nil, nil
		},
	})
	engine.POST("/api/v1/identity/auth/register", presentation.WrapHandler(h.RegisterGuardian))

	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/register",
		`{"email":"not-an-email","password":"Secret1!","displayName":"Guardian","phone":"+84901234567"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"field":"email"`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestConfirmRegistrationOtpWritesTokenCookies(t *testing.T) {
	fake := fakeRegisterUseCase{
		confirmFn: func(_ context.Context, req identitydto.ConfirmRegistrationOTPRequest) (*identitydto.TokenResponse, error) {
			if req.OTPCode != "123456" || req.RegistrationID == nil {
				t.Fatalf("request = %+v", req)
			}
			return &identitydto.TokenResponse{
				AccessToken:                  "access",
				RefreshToken:                 "refresh",
				TokenType:                    "Bearer",
				AccessTokenExpiresInSeconds:  900,
				RefreshTokenExpiresInSeconds: 3600,
				Account: identitydto.TokenAccount{
					ID:          uuid.MustParse("0192f3b0-6f4b-7c3a-9d2e-4b1a2c3d4e5f"),
					Email:       "guardian@example.com",
					DisplayName: "Guardian",
					Roles:       []identitydto.AccountRole{{Role: roleslug.Guardian}},
				},
			}, nil
		},
	}
	h, engine := newTestHandler(fake)
	engine.POST("/api/v1/identity/auth/register/confirm-otp", presentation.WrapHandler(h.ConfirmRegistrationOtp))

	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/register/confirm-otp",
		`{"registrationId":"0192f3b0-6f4b-7c3a-9d2e-4b1a2c3d4e5f","otpCode":"123456"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"accessToken":"access"`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 2 {
		t.Fatalf("cookies = %v", cookies)
	}
	if cookies[0].Name != "access_token" || !cookies[0].HttpOnly {
		t.Fatalf("access cookie = %+v", cookies[0])
	}
}

func TestResendRegistrationOtpAcceptsEmailFallback(t *testing.T) {
	var got identitydto.ResendRegistrationOTPRequest
	fake := fakeRegisterUseCase{
		resendFn: func(_ context.Context, req identitydto.ResendRegistrationOTPRequest) (*identitydto.RegisterAccepted, error) {
			got = req
			return &identitydto.RegisterAccepted{
				RegistrationID:           uuid.MustParse("0192f3b0-6f4b-7c3a-9d2e-4b1a2c3d4e5f"),
				MaskedEmail:              "g***@example.com",
				OTPExpiresInSeconds:      900,
				ResendAvailableInSeconds: 60,
			}, nil
		},
	}
	h, engine := newTestHandler(fake)
	engine.POST("/api/v1/identity/auth/register/resend-otp", presentation.WrapHandler(h.ResendRegistrationOtp))

	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/register/resend-otp",
		`{"email":"guardian@example.com"}`)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if got.RegistrationID != nil || got.Email == nil || *got.Email != "guardian@example.com" {
		t.Fatalf("request = %+v", got)
	}
}

func TestGetRegistrationStatusMapsPath(t *testing.T) {
	registrationID := uuid.MustParse("0192f3b0-6f4b-7c3a-9d2e-4b1a2c3d4e5f")
	fake := fakeRegisterUseCase{
		statusFn: func(_ context.Context, id uuid.UUID) (*identitydto.RegistrationStatus, error) {
			if id != registrationID {
				t.Fatalf("id = %s", id)
			}
			return &identitydto.RegistrationStatus{
				RegistrationID: id,
				Status:         identitydto.RegistrationStatePending,
				MaskedEmail:    "g***@example.com",
			}, nil
		},
	}
	h, engine := newTestHandler(fake)
	engine.GET("/api/v1/identity/auth/registrations/:registrationId", presentation.WrapHandler(h.GetRegistrationStatus))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/identity/auth/registrations/"+registrationID.String(), nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"status":"PENDING"`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestUpdateMyAccountMapsResponse(t *testing.T) {
	accountID := uuid.MustParse("0192f3b0-6f4b-7c3a-9d2e-4b1a2c3d4e5f")
	fake := fakeMeUseCase{
		updateFn: func(_ context.Context, id uuid.UUID, req identitydto.UpdateProfileRequest) (*identitydto.AccountProfile, error) {
			if id != accountID || req.Phone == nil || *req.Phone != "+84901234567" {
				t.Fatalf("id = %s request = %+v", id, req)
			}
			return &identitydto.AccountProfile{
				ID:          id,
				Email:       "guardian@example.com",
				DisplayName: "Guardian",
				Phone:       req.Phone,
				Status:      constants.AccountStatusActive,
				Roles:       []identitydto.AccountRole{{Role: roleslug.Guardian}},
				CreatedAt:   time.Unix(0, 0).UTC(),
				UpdatedAt:   time.Unix(1, 0).UTC(),
			}, nil
		},
	}
	engine := gin.New()
	engine.Use(testErrorHandler)
	h := NewHandler(nil, nil, nil, fake, nil)
	engine.PATCH("/api/v1/identity/accounts/me", func(c *gin.Context) {
		c.Set(contextutils.CtxUserId, accountID)
		presentation.WrapHandler(h.UpdateMyAccount)(c)
	})

	rec := serveJSON(t, engine, http.MethodPatch, "/api/v1/identity/accounts/me",
		`{"phone":"+84901234567"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"displayName":"Guardian"`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestLoginReturnsTokenAndCookies(t *testing.T) {
	fake := fakeLoginUseCase{
		loginFn: func(_ context.Context, req identitydto.LoginRequest) (*identitydto.TokenResponse, error) {
			if req.Email != "guardian@example.com" || req.Password != "Secret1!" {
				t.Fatalf("request = %+v", req)
			}
			token := testTokenResponse()
			return &token, nil
		},
	}
	h, engine := newFullTestHandler(nil, fake, nil, nil)
	engine.POST("/api/v1/identity/auth/login", presentation.WrapHandler(h.Login))

	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/login",
		`{"email":"guardian@example.com","password":"Secret1!"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"accessToken":"access"`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
	if len(rec.Result().Cookies()) != 2 {
		t.Fatalf("cookies = %v", rec.Result().Cookies())
	}
}

func TestLoginRejectsInvalidBody(t *testing.T) {
	h, engine := newFullTestHandler(nil, fakeLoginUseCase{
		loginFn: func(context.Context, identitydto.LoginRequest) (*identitydto.TokenResponse, error) {
			t.Fatal("use case must not run for an invalid body")
			return nil, nil
		},
	}, nil, nil)
	engine.POST("/api/v1/identity/auth/login", presentation.WrapHandler(h.Login))

	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/login",
		`{"email":"not-an-email","password":""}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestGoogleExchangeReturnsToken(t *testing.T) {
	fake := fakeGoogleUseCase{
		exchangeFn: func(_ context.Context, req identitydto.GoogleExchangeRequest) (*identitydto.TokenResponse, error) {
			if req.Code != "code" || req.RedirectURI != "http://localhost:3000" || req.CodeVerifier != "code-verifier-0123456789012345678901234567890123456789" {
				t.Fatalf("request = %+v", req)
			}
			token := testTokenResponse()
			return &token, nil
		},
	}
	h, engine := newFullTestHandler(nil, nil, fake, nil)
	engine.POST("/api/v1/identity/auth/google/exchange", presentation.WrapHandler(h.GoogleExchange))

	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/google/exchange",
		`{"code":"code","redirectUri":"http://localhost:3000","codeVerifier":"code-verifier-0123456789012345678901234567890123456789"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"tokenType":"Bearer"`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestLinkGoogleReturnsProfile(t *testing.T) {
	accountID := uuid.MustParse("0192f3b0-6f4b-7c3a-9d2e-4b1a2c3d4e5f")
	fake := fakeGoogleUseCase{
		linkFn: func(_ context.Context, id uuid.UUID, req identitydto.GoogleExchangeRequest) (*identitydto.AccountProfile, error) {
			if id != accountID || req.Code != "code" {
				t.Fatalf("id = %s request = %+v", id, req)
			}
			profile := testAccountProfile(accountID)
			return &profile, nil
		},
	}
	h, engine := newFullTestHandler(nil, nil, fake, nil)
	engine.POST("/api/v1/identity/auth/google/link", withAccount(accountID, presentation.WrapHandler(h.LinkGoogle)))

	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/google/link",
		`{"code":"code","redirectUri":"http://localhost:3000","codeVerifier":"code-verifier-0123456789012345678901234567890123456789"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"email":"guardian@example.com"`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestRequestGoogleUnlinkReturnsAccepted(t *testing.T) {
	accountID := uuid.MustParse("0192f3b0-6f4b-7c3a-9d2e-4b1a2c3d4e5f")
	fake := fakeGoogleUseCase{
		unlinkFn: func(_ context.Context, id uuid.UUID) error {
			if id != accountID {
				t.Fatalf("id = %s", id)
			}
			return nil
		},
	}
	h, engine := newFullTestHandler(nil, nil, fake, nil)
	engine.POST("/api/v1/identity/auth/google/unlink/request", withAccount(accountID, presentation.WrapHandler(h.RequestGoogleUnlink)))

	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/google/unlink/request", "")

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestConfirmGoogleUnlinkReturnsSuccess(t *testing.T) {
	accountID := uuid.MustParse("0192f3b0-6f4b-7c3a-9d2e-4b1a2c3d4e5f")
	fake := fakeGoogleUseCase{
		confirmFn: func(_ context.Context, id uuid.UUID, req identitydto.GoogleUnlinkConfirmRequest) error {
			if id != accountID || req.OTPCode != "123456" {
				t.Fatalf("id = %s request = %+v", id, req)
			}
			return nil
		},
	}
	h, engine := newFullTestHandler(nil, nil, fake, nil)
	engine.POST("/api/v1/identity/auth/google/unlink/confirm", withAccount(accountID, presentation.WrapHandler(h.ConfirmGoogleUnlink)))

	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/google/unlink/confirm",
		`{"otpCode":"123456"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestGetMyAccountReturnsProfile(t *testing.T) {
	accountID := uuid.MustParse("0192f3b0-6f4b-7c3a-9d2e-4b1a2c3d4e5f")
	fake := fakeMeUseCase{
		getFn: func(_ context.Context, id uuid.UUID) (*identitydto.AccountProfile, error) {
			if id != accountID {
				t.Fatalf("id = %s", id)
			}
			profile := testAccountProfile(accountID)
			return &profile, nil
		},
	}
	h, engine := newFullTestHandler(nil, nil, nil, fake)
	engine.GET("/api/v1/identity/accounts/me", withAccount(accountID, presentation.WrapHandler(h.GetMyAccount)))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/identity/accounts/me", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"displayName":"Guardian"`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestGetRegistrationStatusRejectsInvalidUUID(t *testing.T) {
	h, engine := newTestHandler(nil)
	engine.GET("/api/v1/identity/auth/registrations/:registrationId", presentation.WrapHandler(h.GetRegistrationStatus))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/identity/auth/registrations/not-a-uuid", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestAuthHandlersReturnUseCaseErrors(t *testing.T) {
	t.Run("login", func(t *testing.T) {
		h, engine := newFullTestHandler(nil, fakeLoginUseCase{
			loginFn: func(context.Context, identitydto.LoginRequest) (*identitydto.TokenResponse, error) {
				return nil, apperror.NewUnauthorized("identity.error.auth_required")
			},
		}, nil, nil)
		engine.POST("/api/v1/identity/auth/login", presentation.WrapHandler(h.Login))
		rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/login", `{"email":"guardian@example.com","password":"Secret1!"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("google exchange", func(t *testing.T) {
		h, engine := newFullTestHandler(nil, nil, fakeGoogleUseCase{
			exchangeFn: func(context.Context, identitydto.GoogleExchangeRequest) (*identitydto.TokenResponse, error) {
				return nil, apperror.NewServiceUnavailable("identity.error.upstream_unavailable")
			},
		}, nil)
		engine.POST("/api/v1/identity/auth/google/exchange", presentation.WrapHandler(h.GoogleExchange))
		rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/google/exchange", `{"code":"code","redirectUri":"http://localhost:3000","codeVerifier":"code-verifier-0123456789012345678901234567890123456789"}`)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("google link", func(t *testing.T) {
		accountID := uuid.New()
		h, engine := newFullTestHandler(nil, nil, fakeGoogleUseCase{
			linkFn: func(context.Context, uuid.UUID, identitydto.GoogleExchangeRequest) (*identitydto.AccountProfile, error) {
				return nil, apperror.NewForbidden("identity.error.forbidden")
			},
		}, nil)
		engine.POST("/api/v1/identity/auth/google/link", withAccount(accountID, presentation.WrapHandler(h.LinkGoogle)))
		rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/google/link", `{"code":"code","redirectUri":"http://localhost:3000","codeVerifier":"code-verifier-0123456789012345678901234567890123456789"}`)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("unlink request", func(t *testing.T) {
		accountID := uuid.New()
		h, engine := newFullTestHandler(nil, nil, fakeGoogleUseCase{
			unlinkFn: func(context.Context, uuid.UUID) error { return apperror.NewConflict("identity.error.conflict") },
		}, nil)
		engine.POST("/api/v1/identity/auth/google/unlink/request", withAccount(accountID, presentation.WrapHandler(h.RequestGoogleUnlink)))
		rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/google/unlink/request", "")
		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("unlink confirm", func(t *testing.T) {
		accountID := uuid.New()
		h, engine := newFullTestHandler(nil, nil, fakeGoogleUseCase{
			confirmFn: func(context.Context, uuid.UUID, identitydto.GoogleUnlinkConfirmRequest) error {
				return apperror.NewBadRequest("identity.error.otp_invalid")
			},
		}, nil)
		engine.POST("/api/v1/identity/auth/google/unlink/confirm", withAccount(accountID, presentation.WrapHandler(h.ConfirmGoogleUnlink)))
		rec := serveJSON(t, engine, http.MethodPost, "/api/v1/identity/auth/google/unlink/confirm", `{"otpCode":"123456"}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
	})
}

func TestMeHandlerReturnsUseCaseErrors(t *testing.T) {
	accountID := uuid.New()
	fake := fakeMeUseCase{
		getFn: func(context.Context, uuid.UUID) (*identitydto.AccountProfile, error) {
			return nil, apperror.NewUnauthorized("identity.error.auth_required")
		},
		updateFn: func(context.Context, uuid.UUID, identitydto.UpdateProfileRequest) (*identitydto.AccountProfile, error) {
			return nil, apperror.NewBadRequest("validation.required")
		},
	}
	h, engine := newFullTestHandler(nil, nil, nil, fake)
	engine.GET("/api/v1/identity/accounts/me", withAccount(accountID, presentation.WrapHandler(h.GetMyAccount)))
	engine.PATCH("/api/v1/identity/accounts/me", withAccount(accountID, presentation.WrapHandler(h.UpdateMyAccount)))

	getRec := httptest.NewRecorder()
	engine.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/api/v1/identity/accounts/me", nil))
	if getRec.Code != http.StatusUnauthorized {
		t.Fatalf("GET status = %d", getRec.Code)
	}

	patchRec := serveJSON(t, engine, http.MethodPatch, "/api/v1/identity/accounts/me", `{"displayName":"Valid Name"}`)
	if patchRec.Code != http.StatusBadRequest {
		t.Fatalf("PATCH status = %d, body = %s", patchRec.Code, patchRec.Body.String())
	}
}

func TestAuthCookieWriterDefaultsAndSameSite(t *testing.T) {
	token := testTokenResponse()
	cases := []struct {
		name     string
		cookie   commerceconfig.IdentityCookie
		wantName string
		wantPath string
	}{
		{name: "defaults", cookie: commerceconfig.IdentityCookie{}, wantName: "access_token", wantPath: "/"},
		{name: "strict", cookie: commerceconfig.IdentityCookie{AccessName: " custom ", SameSite: "Strict"}, wantName: "custom", wantPath: "/"},
		{name: "none", cookie: commerceconfig.IdentityCookie{AccessName: "access", SameSite: "None", RefreshPath: "/refresh"}, wantName: "access", wantPath: "/"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			NewAuthCookieWriter(tc.cookie).Write(c, token)
			cookies := rec.Result().Cookies()
			if len(cookies) != 2 {
				t.Fatalf("cookies = %v", cookies)
			}
			if cookies[0].Name != tc.wantName || cookies[0].Path != tc.wantPath {
				t.Fatalf("access cookie = %+v", cookies[0])
			}
		})
	}
}
