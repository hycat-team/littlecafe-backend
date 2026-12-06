package security

import (
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security/tokenutils"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/jwttype"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/jwtutils"
)

// TokenServiceOptions configures the ES256 access-token signer and opaque
// refresh-token generator. It is built from the shared jwt config plus
// identity.access_token_ttl_seconds / identity.refresh_token_ttl_seconds.
type TokenServiceOptions struct {
	PrivateKey      *ecdsa.PrivateKey
	Issuer          string
	Audience        string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

// TokenService implements ports.TokenService. It never touches persistence.
type TokenService struct {
	privateKey      *ecdsa.PrivateKey
	issuer          string
	audience        string
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

// NewTokenService validates the signing key and TTLs, then builds the token
// service. Empty issuer/audience fall back to the shared defaults that mirror
// configs/base.yaml.
func NewTokenService(opts TokenServiceOptions) (*TokenService, error) {
	if opts.PrivateKey == nil {
		return nil, fmt.Errorf("token service: private key is required")
	}
	if opts.AccessTokenTTL <= 0 {
		return nil, fmt.Errorf("token service: access token TTL must be positive")
	}
	if opts.RefreshTokenTTL <= 0 {
		return nil, fmt.Errorf("token service: refresh token TTL must be positive")
	}

	issuer := strings.TrimSpace(opts.Issuer)
	if issuer == "" {
		issuer = jwtutils.DefaultIssuer
	}
	audience := strings.TrimSpace(opts.Audience)
	if audience == "" {
		audience = jwtutils.DefaultAudience
	}
	return &TokenService{
		privateKey:      opts.PrivateKey,
		issuer:          issuer,
		audience:        audience,
		accessTokenTTL:  opts.AccessTokenTTL,
		refreshTokenTTL: opts.RefreshTokenTTL,
	}, nil
}

// SignAccessToken signs the current account roles and token version as an ES256
// access token. The caller is responsible for loading the authoritative state
// and persisting any rotation metadata.
func (s *TokenService) SignAccessToken(input ports.AccessTokenInput) (*ports.IssuedAccessToken, error) {
	if len(input.Roles) == 0 {
		return nil, fmt.Errorf("token service: at least one role is required")
	}

	now := time.Now().UTC()
	expiresAt := now.Add(s.accessTokenTTL)
	jti := uuid.NewString()

	claims := &jwtutils.CustomClaims{
		Email:        input.Email,
		Roles:        append([]jwtutils.RoleClaim(nil), input.Roles...),
		TokenVersion: input.TokenVersion,
		Type:         jwttype.AccessToken,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   input.AccountID.String(),
			Issuer:    s.issuer,
			Audience:  jwt.ClaimStrings{s.audience},
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        jti,
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodES256, claims).SignedString(s.privateKey)
	if err != nil {
		return nil, fmt.Errorf("token service: sign access token: %w", err)
	}
	return &ports.IssuedAccessToken{
		Token:     signed,
		ExpiresAt: expiresAt,
		ExpiresIn: s.accessTokenTTL,
		JTI:       jti,
	}, nil
}

// NewRefreshToken creates a new opaque refresh token and its storage digest.
func (s *TokenService) NewRefreshToken() (*ports.IssuedRefreshToken, error) {
	plain, digest, err := tokenutils.NewRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("token service: generate refresh token: %w", err)
	}
	now := time.Now().UTC()
	return &ports.IssuedRefreshToken{
		Token:     plain,
		Digest:    digest,
		ExpiresAt: now.Add(s.refreshTokenTTL),
		ExpiresIn: s.refreshTokenTTL,
	}, nil
}

// DigestRefreshToken hashes a presented opaque refresh token. Only the digest
// is ever looked up or stored.
func (s *TokenService) DigestRefreshToken(token string) string {
	return tokenutils.Digest(token)
}

// LoadECDSAPrivateKey reads an EC private key (SEC1 or PKCS#8 PEM) for ES256
// signing. Only Commerce holds this key.
func LoadECDSAPrivateKey(path string) (*ecdsa.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read EC private key: %w", err)
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, fmt.Errorf("decode EC private key: invalid PEM block")
	}
	if key, err := x509.ParseECPrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse EC private key: %w", err)
	}
	ecKey, ok := key.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("PKCS#8 key is not an ECDSA private key")
	}
	return ecKey, nil
}

var _ ports.TokenService = (*TokenService)(nil)
