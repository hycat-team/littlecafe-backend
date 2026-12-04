package middleware

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/jwttype"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/jwtutils"
)

type fakeBlacklist struct {
	revoked bool
	err     error
}

func (f fakeBlacklist) IsTokenBlacklisted(context.Context, string) (bool, error) {
	return f.revoked, f.err
}

type fakeStateChecker struct {
	err error
}

func (f fakeStateChecker) Check(context.Context, uuid.UUID, int64) error {
	return f.err
}

func newAuthKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	return key
}

func newAuthClaims() *jwtutils.CustomClaims {
	return &jwtutils.CustomClaims{
		Email:        "guardian@example.com",
		Roles:        []jwtutils.RoleClaim{{Role: roleslug.Guardian}},
		TokenVersion: 1,
		Type:         jwttype.AccessToken,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.NewString(),
			Issuer:    jwtutils.DefaultIssuer,
			Audience:  jwt.ClaimStrings{jwtutils.DefaultAudience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        uuid.NewString(),
		},
	}
}

func signAuthToken(t *testing.T, key *ecdsa.PrivateKey, claims *jwtutils.CustomClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodES256, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func newAuthTestEngine(mw *AuthMiddleware, useOptional bool, handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(GlobalErrorHandler(stubLogger{}, "production"))
	if useOptional {
		engine.Use(mw.OptionalHandle())
	} else {
		engine.Use(mw.Handle())
	}
	engine.GET("/test", handler)
	return engine
}

func serveAuthRequest(engine *gin.Engine, authorization string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestAuthMiddlewareHandleSetsContext(t *testing.T) {
	key := newAuthKey(t)
	branch := uuid.New()
	claims := newAuthClaims()
	claims.Roles = []jwtutils.RoleClaim{
		{Role: roleslug.Guardian},
		{Role: roleslug.Manager, BranchID: &branch},
	}

	mw := NewAuthMiddleware(&key.PublicKey, "", "")
	engine := newAuthTestEngine(mw, false, func(c *gin.Context) {
		userID, err := contextutils.GetUserId(c)
		if err != nil {
			t.Errorf("user: %v", err)
		}
		email, err := contextutils.GetEmail(c)
		if err != nil || email != "guardian@example.com" {
			t.Errorf("email = %q, %v", email, err)
		}
		roles, err := contextutils.GetRoles(c)
		if err != nil || len(roles) != 2 {
			t.Errorf("roles = %+v, %v", roles, err)
		}
		if _, ok := contextutils.GetBranchId(c); ok {
			t.Error("auth middleware must not set a branch scope")
		}
		token, err := contextutils.GetAccessToken(c)
		if err != nil || token == "" {
			t.Errorf("token = %q, %v", token, err)
		}
		if userID == uuid.Nil {
			t.Error("user id must not be nil")
		}
		c.Status(http.StatusOK)
	})

	rec := serveAuthRequest(engine, "Bearer "+signAuthToken(t, key, claims), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestAuthMiddlewareHandleRejectsMissingToken(t *testing.T) {
	key := newAuthKey(t)
	engine := newAuthTestEngine(NewAuthMiddleware(&key.PublicKey, "", ""), false, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rec := serveAuthRequest(engine, "", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAuthMiddlewareHandleRejectsInvalidTokens(t *testing.T) {
	key := newAuthKey(t)
	otherKey := newAuthKey(t)

	cases := []struct {
		name   string
		header string
	}{
		{"garbage", "Bearer not-a-token"},
		{"wrong signature", "Bearer " + signAuthToken(t, otherKey, newAuthClaims())},
		{"malformed header", "Token abc"},
		{"missing scheme", signAuthToken(t, key, newAuthClaims())},
	}

	engine := newAuthTestEngine(NewAuthMiddleware(&key.PublicKey, "", ""), false, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := serveAuthRequest(engine, tc.header, nil)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", rec.Code)
			}
		})
	}
}

func TestAuthMiddlewareHandleRejectsRefreshToken(t *testing.T) {
	key := newAuthKey(t)
	claims := newAuthClaims()
	claims.Type = jwttype.RefreshToken

	engine := newAuthTestEngine(NewAuthMiddleware(&key.PublicKey, "", ""), false, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	rec := serveAuthRequest(engine, "Bearer "+signAuthToken(t, key, claims), nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAuthMiddlewareHandleRejectsInvalidSubject(t *testing.T) {
	key := newAuthKey(t)
	claims := newAuthClaims()
	claims.Subject = "not-a-uuid"

	engine := newAuthTestEngine(NewAuthMiddleware(&key.PublicKey, "", ""), false, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	rec := serveAuthRequest(engine, "Bearer "+signAuthToken(t, key, claims), nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAuthMiddlewareHandleReadsAccessTokenCookie(t *testing.T) {
	key := newAuthKey(t)
	token := signAuthToken(t, key, newAuthClaims())

	engine := newAuthTestEngine(NewAuthMiddleware(&key.PublicKey, "", ""), false, func(c *gin.Context) {
		if _, err := contextutils.GetUserId(c); err != nil {
			t.Errorf("user: %v", err)
		}
		c.Status(http.StatusOK)
	})

	rec := serveAuthRequest(engine, "", &http.Cookie{Name: accessTokenCookieName, Value: token})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestAuthMiddlewareHandleRejectsBlacklistedToken(t *testing.T) {
	key := newAuthKey(t)
	token := signAuthToken(t, key, newAuthClaims())
	mw := NewAuthMiddleware(&key.PublicKey, "", "", fakeBlacklist{revoked: true})

	engine := newAuthTestEngine(mw, false, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	rec := serveAuthRequest(engine, "Bearer "+token, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAuthMiddlewareHandleFailsClosedWhenBlacklistIsUnavailable(t *testing.T) {
	key := newAuthKey(t)
	token := signAuthToken(t, key, newAuthClaims())
	mw := NewAuthMiddleware(&key.PublicKey, "", "", fakeBlacklist{err: errors.New("redis down")})

	engine := newAuthTestEngine(mw, false, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	rec := serveAuthRequest(engine, "Bearer "+token, nil)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestAuthMiddlewareOptionalHandleAllowsAnonymous(t *testing.T) {
	key := newAuthKey(t)
	engine := newAuthTestEngine(NewAuthMiddleware(&key.PublicKey, "", ""), true, func(c *gin.Context) {
		if _, err := contextutils.GetUserId(c); err == nil {
			t.Error("anonymous request must not carry a user id")
		}
		c.Status(http.StatusOK)
	})

	rec := serveAuthRequest(engine, "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestAuthMiddlewareOptionalHandleRejectsInvalidToken(t *testing.T) {
	key := newAuthKey(t)
	engine := newAuthTestEngine(NewAuthMiddleware(&key.PublicKey, "", ""), true, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rec := serveAuthRequest(engine, "Bearer not-a-token", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAuthMiddlewareStateChecker(t *testing.T) {
	key := newAuthKey(t)
	cases := []struct {
		name      string
		err       error
		want      int
		challenge string
	}{
		{name: "active", want: http.StatusOK},
		{name: "version mismatch", err: apperror.ErrInvalidAccessToken(), want: http.StatusUnauthorized, challenge: authChallengeInvalidToken},
		{name: "disabled", err: apperror.NewForbidden(i18n.ErrorForbiddenAccess), want: http.StatusForbidden},
		{name: "unavailable", err: apperror.NewServiceUnavailable(i18n.ErrorUpstreamUnavailable), want: http.StatusServiceUnavailable},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mw := NewAuthMiddlewareWithStateChecker(&key.PublicKey, "", "", fakeStateChecker{err: tc.err})
			engine := newAuthTestEngine(mw, false, func(c *gin.Context) {
				c.Status(http.StatusOK)
			})
			rec := serveAuthRequest(engine, "Bearer "+signAuthToken(t, key, newAuthClaims()), nil)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
			if tc.challenge != "" && rec.Header().Get("WWW-Authenticate") != tc.challenge {
				t.Fatalf("challenge = %q, want %q", rec.Header().Get("WWW-Authenticate"), tc.challenge)
			}
		})
	}
}

func TestAuthMiddlewareOptionalHandleSetsContext(t *testing.T) {
	key := newAuthKey(t)
	engine := newAuthTestEngine(NewAuthMiddleware(&key.PublicKey, "", ""), true, func(c *gin.Context) {
		if _, err := contextutils.GetUserId(c); err != nil {
			t.Errorf("user: %v", err)
		}
		c.Status(http.StatusOK)
	})

	rec := serveAuthRequest(engine, "Bearer "+signAuthToken(t, key, newAuthClaims()), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}
