package middleware

import (
	"context"
	"crypto/ecdsa"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	sharedauth "github.com/hycat-team/littlecafe-backend/shared/application/auth"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/jwttype"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/jwtutils"
)

const (
	accessTokenCookieName     = "access_token"
	bearerPrefix              = "Bearer"
	authChallengeBearer       = "Bearer"
	authChallengeInvalidToken = `Bearer error="invalid_token"`
)

// TokenBlacklistChecker is the narrow revocation port the auth middleware
// needs. shared/infrastructure/security.RedisTokenBlacklistService satisfies it.
type TokenBlacklistChecker interface {
	IsTokenBlacklisted(ctx context.Context, token string) (bool, error)
}

// AuthMiddleware validates ES256 access tokens and stores the verified identity
// on the Gin context. Token-version and account-status checks are delegated to
// an optional auth.StateChecker so the middleware stays transport-agnostic.
type AuthMiddleware struct {
	publicKey    *ecdsa.PublicKey
	issuer       string
	audience     string
	blacklist    TokenBlacklistChecker
	stateChecker sharedauth.StateChecker
}

// NewAuthMiddleware builds the middleware. Empty issuer/audience values use the
// shared defaults; the optional blacklist checker adds session revocation.
func NewAuthMiddleware(publicKey *ecdsa.PublicKey, issuer, audience string, blacklist ...TokenBlacklistChecker) *AuthMiddleware {
	middleware := &AuthMiddleware{
		publicKey: publicKey,
		issuer:    strings.TrimSpace(issuer),
		audience:  strings.TrimSpace(audience),
	}
	if middleware.issuer == "" {
		middleware.issuer = jwtutils.DefaultIssuer
	}
	if middleware.audience == "" {
		middleware.audience = jwtutils.DefaultAudience
	}
	if len(blacklist) > 0 {
		middleware.blacklist = blacklist[0]
	}
	return middleware
}

// NewAuthMiddlewareWithStateChecker builds the middleware with an auth-state
// checker for token version and account status validation.
func NewAuthMiddlewareWithStateChecker(publicKey *ecdsa.PublicKey, issuer, audience string, checker sharedauth.StateChecker, blacklist ...TokenBlacklistChecker) *AuthMiddleware {
	middleware := NewAuthMiddleware(publicKey, issuer, audience, blacklist...)
	middleware.stateChecker = checker
	return middleware
}

// Handle requires a valid access token and aborts with 401 when it is missing or
// invalid.
func (m *AuthMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, present := accessTokenFromRequest(c)
		if !present {
			c.Header("WWW-Authenticate", authChallengeBearer)
			c.Error(apperror.ErrUnauthorized())
			c.Abort()
			return
		}

		claims, err := m.authenticate(c.Request.Context(), token)
		if err != nil {
			setAuthChallenge(c, err)
			c.Error(err)
			c.Abort()
			return
		}

		if err := setAuthContext(c, token, claims); err != nil {
			c.Header("WWW-Authenticate", authChallengeInvalidToken)
			c.Error(err)
			c.Abort()
			return
		}

		c.Next()
	}
}

// OptionalHandle parses the token when present. A missing token continues as an
// anonymous request; a present but invalid token still aborts with 401.
func (m *AuthMiddleware) OptionalHandle() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, present := accessTokenFromRequest(c)
		if !present {
			c.Next()
			return
		}

		claims, err := m.authenticate(c.Request.Context(), token)
		if err != nil {
			setAuthChallenge(c, err)
			c.Error(err)
			c.Abort()
			return
		}

		if err := setAuthContext(c, token, claims); err != nil {
			c.Header("WWW-Authenticate", authChallengeInvalidToken)
			c.Error(err)
			c.Abort()
			return
		}

		c.Next()
	}
}

func (m *AuthMiddleware) authenticate(ctx context.Context, token string) (*jwtutils.CustomClaims, error) {
	claims, err := jwtutils.ValidateTokenES256(
		token,
		jwttype.AccessToken,
		m.publicKey,
		jwtutils.WithIssuer(m.issuer),
		jwtutils.WithAudience(m.audience),
	)
	if err != nil {
		return nil, err
	}

	if m.blacklist != nil {
		revoked, err := m.blacklist.IsTokenBlacklisted(ctx, token)
		if err != nil {
			return nil, apperror.NewServiceUnavailable(i18n.ErrorUpstreamUnavailable)
		}
		if revoked {
			return nil, apperror.ErrInvalidAccessToken()
		}
	}

	if m.stateChecker != nil {
		accountID, err := uuid.Parse(claims.Subject)
		if err != nil {
			return nil, apperror.ErrInvalidAccessToken()
		}
		if err := m.stateChecker.Check(ctx, accountID, claims.TokenVersion); err != nil {
			return nil, err
		}
	}

	return claims, nil
}

// setAuthChallenge marks a 401 caused by an invalid or expired access token.
// Clients refresh once on this challenge; a missing token uses plain "Bearer".
func setAuthChallenge(c *gin.Context, err error) {
	if appErr := apperror.From(err); appErr != nil && appErr.Status == http.StatusUnauthorized {
		c.Header("WWW-Authenticate", authChallengeInvalidToken)
	}
}

func setAuthContext(c *gin.Context, token string, claims *jwtutils.CustomClaims) error {
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return apperror.ErrInvalidAccessToken()
	}

	roles := make([]contextutils.Role, 0, len(claims.Roles))
	for _, role := range claims.Roles {
		roles = append(roles, contextutils.Role{
			Slug:     role.Role,
			BranchID: role.BranchID,
		})
	}

	contextutils.SetAuth(c, userID, claims.Email, roles, token)
	return nil
}

// accessTokenFromRequest reads Authorization: Bearer first, then the access_token
// cookie. present is true for a malformed Authorization header so it is rejected
// rather than silently treated as anonymous.
func accessTokenFromRequest(c *gin.Context) (token string, present bool) {
	header := strings.TrimSpace(c.GetHeader("Authorization"))
	if header != "" {
		parts := strings.Fields(header)
		if len(parts) != 2 || !strings.EqualFold(parts[0], bearerPrefix) || parts[1] == "" {
			return "", true
		}
		return parts[1], true
	}

	cookie, err := c.Cookie(accessTokenCookieName)
	if err != nil {
		return "", false
	}
	cookie = strings.TrimSpace(cookie)
	if cookie == "" {
		return "", true
	}
	return cookie, true
}
