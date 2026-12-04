package middleware

import (
	"context"
	"crypto/ecdsa"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/jwttype"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/jwtutils"
)

const (
	accessTokenCookieName = "access_token"
	bearerPrefix          = "Bearer"
)

// TokenBlacklistChecker is the narrow revocation port the auth middleware
// needs. shared/infrastructure/security.RedisTokenBlacklistService satisfies it.
type TokenBlacklistChecker interface {
	IsTokenBlacklisted(ctx context.Context, token string) (bool, error)
}

// AuthMiddleware validates ES256 access tokens and stores the verified identity
// on the Gin context. It never reads sessions from the database; token version
// and account status checks are layered on separately (T051).
type AuthMiddleware struct {
	publicKey *ecdsa.PublicKey
	issuer    string
	audience  string
	blacklist TokenBlacklistChecker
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

// Handle requires a valid access token and aborts with 401 when it is missing or
// invalid.
func (m *AuthMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, present := accessTokenFromRequest(c)
		if !present {
			c.Error(apperror.ErrUnauthorized())
			c.Abort()
			return
		}

		claims, err := m.authenticate(c.Request.Context(), token)
		if err != nil {
			c.Error(err)
			c.Abort()
			return
		}

		if err := setAuthContext(c, token, claims); err != nil {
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
			c.Error(err)
			c.Abort()
			return
		}

		if err := setAuthContext(c, token, claims); err != nil {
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

	return claims, nil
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

	branchID := uuid.Nil
	if claims.BranchID != nil {
		branchID = *claims.BranchID
	}

	contextutils.SetAuth(c, userID, claims.Email, roles, branchID, token)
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
