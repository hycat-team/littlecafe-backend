package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

type fakeSessionUseCase struct {
	refreshFn   func(context.Context, string) (*identitydto.TokenResponse, error)
	logoutFn    func(context.Context, uuid.UUID, string, string) error
	logoutAllFn func(context.Context, uuid.UUID, string) error
}

func (f fakeSessionUseCase) Refresh(ctx context.Context, refreshToken string) (*identitydto.TokenResponse, error) {
	return f.refreshFn(ctx, refreshToken)
}

func (f fakeSessionUseCase) Logout(ctx context.Context, accountID uuid.UUID, accessToken, refreshToken string) error {
	return f.logoutFn(ctx, accountID, accessToken, refreshToken)
}

func (f fakeSessionUseCase) LogoutAll(ctx context.Context, accountID uuid.UUID, accessToken string) error {
	return f.logoutAllFn(ctx, accountID, accessToken)
}

func sessionTokenResponse() *identitydto.TokenResponse {
	return &identitydto.TokenResponse{
		AccessToken:                  "new-access",
		RefreshToken:                 "new-refresh",
		TokenType:                    "Bearer",
		AccessTokenExpiresInSeconds:  900,
		RefreshTokenExpiresInSeconds: 2592000,
		Account: identitydto.TokenAccount{
			ID:          uuid.MustParse("018f0000-0000-7000-8000-000000000001"),
			Email:       "guardian@example.com",
			DisplayName: "Guardian One",
		},
	}
}

func newSessionTestEngine(useCase SessionUseCase) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(testErrorHandler)
	engine.Use(func(c *gin.Context) {
		c.Set(contextutils.CtxUserId, uuid.MustParse("018f0000-0000-7000-8000-000000000001"))
		c.Set(contextutils.CtxAccessToken, "current-access")
	})
	cookies := NewAuthCookieWriter(commerceconfig.IdentityCookie{
		AccessName:  "access_token",
		RefreshName: "refresh_token",
		RefreshPath: "/api/v1/identity/auth",
	})
	h := NewSessionHandler(useCase, cookies)
	engine.POST("/refresh", presentation.WrapHandler(h.Refresh))
	engine.POST("/logout", presentation.WrapHandler(h.Logout))
	engine.POST("/logout-all", presentation.WrapHandler(h.LogoutAll))
	return engine
}

func TestSessionHandlerRefreshAcceptsBodyToken(t *testing.T) {
	var received string
	engine := newSessionTestEngine(fakeSessionUseCase{
		refreshFn: func(_ context.Context, token string) (*identitydto.TokenResponse, error) {
			received = token
			return sessionTokenResponse(), nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/refresh", strings.NewReader(`{"refreshToken":"body-token"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "cookie-token"})
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if received != "body-token" {
		t.Fatalf("refresh token = %q, want body token", received)
	}

	var body struct {
		Data struct {
			AccessToken  string `json:"accessToken"`
			RefreshToken string `json:"refreshToken"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Data.AccessToken != "new-access" || body.Data.RefreshToken != "new-refresh" {
		t.Fatalf("response data = %+v", body.Data)
	}
	assertCookieValue(t, rec, "access_token", "new-access")
	assertCookieValue(t, rec, "refresh_token", "new-refresh")
}

func TestSessionHandlerRefreshFallsBackToCookie(t *testing.T) {
	var received string
	engine := newSessionTestEngine(fakeSessionUseCase{
		refreshFn: func(_ context.Context, token string) (*identitydto.TokenResponse, error) {
			received = token
			return sessionTokenResponse(), nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "cookie-token"})
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if received != "cookie-token" {
		t.Fatalf("refresh token = %q, want cookie token", received)
	}
}

func TestSessionHandlerRefreshRejectsBlankToken(t *testing.T) {
	engine := newSessionTestEngine(fakeSessionUseCase{
		refreshFn: func(_ context.Context, token string) (*identitydto.TokenResponse, error) {
			if strings.TrimSpace(token) != "" {
				t.Fatalf("token = %q, want blank", token)
			}
			return nil, apperror.ErrUnauthorized()
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestSessionHandlerLogoutRevokesAndClearsCookies(t *testing.T) {
	var gotAccount uuid.UUID
	var gotAccess, gotRefresh string
	engine := newSessionTestEngine(fakeSessionUseCase{
		logoutFn: func(_ context.Context, accountID uuid.UUID, accessToken, refreshToken string) error {
			gotAccount, gotAccess, gotRefresh = accountID, accessToken, refreshToken
			return nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader(`{"refreshToken":"body-refresh"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if gotAccount != uuid.MustParse("018f0000-0000-7000-8000-000000000001") {
		t.Fatalf("account = %s", gotAccount)
	}
	if gotAccess != "current-access" {
		t.Fatalf("access token = %q", gotAccess)
	}
	if gotRefresh != "body-refresh" {
		t.Fatalf("refresh token = %q", gotRefresh)
	}
	assertCookieCleared(t, rec, "access_token")
	assertCookieCleared(t, rec, "refresh_token")
}

func TestSessionHandlerLogoutAllRevokesAndClearsCookies(t *testing.T) {
	var called bool
	engine := newSessionTestEngine(fakeSessionUseCase{
		logoutAllFn: func(_ context.Context, accountID uuid.UUID, accessToken string) error {
			called = true
			if accountID != uuid.MustParse("018f0000-0000-7000-8000-000000000001") || accessToken != "current-access" {
				t.Fatalf("logout-all args = %s/%q", accountID, accessToken)
			}
			return nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/logout-all", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !called {
		t.Fatal("logout-all use case was not called")
	}
	assertCookieCleared(t, rec, "access_token")
	assertCookieCleared(t, rec, "refresh_token")
}

func assertCookieValue(t *testing.T, rec *httptest.ResponseRecorder, name, want string) {
	t.Helper()
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == name {
			if cookie.Value != want {
				t.Fatalf("cookie %s = %q, want %q", name, cookie.Value, want)
			}
			return
		}
	}
	t.Fatalf("cookie %s missing from %v", name, rec.Header().Values("Set-Cookie"))
}

func assertCookieCleared(t *testing.T, rec *httptest.ResponseRecorder, name string) {
	t.Helper()
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == name {
			if cookie.Value != "" || cookie.MaxAge >= 0 {
				t.Fatalf("cookie %s = %q maxAge=%d, want cleared", name, cookie.Value, cookie.MaxAge)
			}
			return
		}
	}
	t.Fatalf("cookie %s missing from %v", name, rec.Header().Values("Set-Cookie"))
}
