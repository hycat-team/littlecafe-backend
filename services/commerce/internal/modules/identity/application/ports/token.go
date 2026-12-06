package ports

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/jwtutils"
)

// AccessTokenInput carries the current authoritative account state used to sign
// one short-lived ES256 access token.
type AccessTokenInput struct {
	AccountID    uuid.UUID
	Email        string
	Roles        []jwtutils.RoleClaim
	TokenVersion int64
}

// IssuedAccessToken is a signed access token and its public metadata.
type IssuedAccessToken struct {
	Token     string
	ExpiresAt time.Time
	ExpiresIn time.Duration
	JTI       string
}

// IssuedRefreshToken is an opaque refresh token, its SHA-256 digest for
// persistence, and its expiry. The plain token is never persisted.
type IssuedRefreshToken struct {
	Token     string
	Digest    string
	ExpiresAt time.Time
	ExpiresIn time.Duration
}

// TokenService signs access tokens, generates opaque refresh tokens and hashes
// a presented refresh token for digest lookup. It is pure: persistence and
// rotation belong to the caller's use case.
type TokenService interface {
	SignAccessToken(input AccessTokenInput) (*IssuedAccessToken, error)
	NewRefreshToken() (*IssuedRefreshToken, error)
	DigestRefreshToken(token string) string
}
