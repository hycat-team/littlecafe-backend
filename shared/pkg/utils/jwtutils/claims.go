package jwtutils

import (
	"crypto/ecdsa"
	"strings"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/jwttype"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

const (
	// DefaultIssuer mirrors configs/base.yaml jwt.issuer. Callers that need the
	// configured value pass WithIssuer.
	DefaultIssuer = "littlecafe"
	// DefaultAudience mirrors configs/base.yaml jwt.audience. Callers that need
	// the configured value pass WithAudience.
	DefaultAudience = "littlecafe-api"
)

// RoleClaim is one active branch-aware role granted to the account. BranchID is
// set only for STAFF and MANAGER grants.
type RoleClaim struct {
	Role     roleslug.RoleSlug `json:"role"`
	BranchID *uuid.UUID        `json:"branchId,omitempty"`
}

// CustomClaims is the ES256 access/refresh token payload shared by every
// service. TokenVersion is compared with the account auth state on each request
// so grant, status and password changes invalidate old access tokens.
type CustomClaims struct {
	Email        string          `json:"email"`
	Roles        []RoleClaim     `json:"roles"`
	BranchID     *uuid.UUID      `json:"branchId,omitempty"`
	TokenVersion int64           `json:"ver"`
	Type         jwttype.JwtType `json:"type"`

	jwt.RegisteredClaims
}

type validationOptions struct {
	issuer   string
	audience string
}

// ValidationOption customizes issuer/audience validation.
type ValidationOption func(*validationOptions)

// WithIssuer overrides the expected iss claim.
func WithIssuer(issuer string) ValidationOption {
	return func(opts *validationOptions) {
		if strings.TrimSpace(issuer) != "" {
			opts.issuer = strings.TrimSpace(issuer)
		}
	}
}

// WithAudience overrides the expected aud claim.
func WithAudience(audience string) ValidationOption {
	return func(opts *validationOptions) {
		if strings.TrimSpace(audience) != "" {
			opts.audience = strings.TrimSpace(audience)
		}
	}
}

func ValidateTokenES256(tokenString string, expectedTokenType jwttype.JwtType, publicKey *ecdsa.PublicKey, opts ...ValidationOption) (*CustomClaims, error) {
	if publicKey == nil {
		return nil, apperror.NewInternalError(i18n.ErrorJWTMissingPublicKey)
	}

	options := validationOptions{issuer: DefaultIssuer, audience: DefaultAudience}
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}

	claims := &CustomClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodES256.Alg() {
			return nil, apperror.ErrUnexpectedSigningToken()
		}
		return publicKey, nil
	})
	if err != nil || !token.Valid || claims.Type != expectedTokenType {
		return nil, apperror.ErrInvalidAccessToken()
	}
	if !claims.hasIssuer(options.issuer) || !claims.hasAudience(options.audience) || !claims.validRoles() {
		return nil, apperror.ErrInvalidAccessToken()
	}
	return claims, nil
}

func (c *CustomClaims) hasIssuer(expected string) bool {
	return c.Issuer == expected
}

func (c *CustomClaims) hasAudience(expected string) bool {
	for _, audience := range c.Audience {
		if audience == expected {
			return true
		}
	}
	return false
}

func (c *CustomClaims) validRoles() bool {
	if len(c.Roles) == 0 {
		return false
	}
	for _, claim := range c.Roles {
		if !claim.Role.IsValid() {
			return false
		}
		if claim.Role.IsBranchScoped() {
			if claim.BranchID == nil || *claim.BranchID == uuid.Nil {
				return false
			}
			continue
		}
		if claim.BranchID != nil && *claim.BranchID != uuid.Nil {
			return false
		}
	}
	return true
}
