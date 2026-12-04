package jwtutils

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/jwttype"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

func newPrivateKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	return key
}

func newClaims(tokenType jwttype.JwtType) *CustomClaims {
	return &CustomClaims{
		Email: "user@example.com",
		Roles: []RoleClaim{
			{Role: roleslug.Guardian},
			{Role: roleslug.Staff, BranchID: branchID(uuid.New())},
		},
		TokenVersion: 3,
		Type:         tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.NewString(),
			Issuer:    DefaultIssuer,
			Audience:  jwt.ClaimStrings{DefaultAudience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        uuid.NewString(),
		},
	}
}

func branchID(id uuid.UUID) *uuid.UUID {
	return &id
}

func signToken(t *testing.T, key any, method jwt.SigningMethod, claims *CustomClaims) string {
	t.Helper()
	signed, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func TestValidateTokenES256(t *testing.T) {
	key := newPrivateKey(t)
	claims := newClaims(jwttype.AccessToken)
	valid := signToken(t, key, jwt.SigningMethodES256, claims)

	got, err := ValidateTokenES256(valid, jwttype.AccessToken, &key.PublicKey)
	if err != nil {
		t.Fatalf("ValidateTokenES256: %v", err)
	}
	if got.Email != "user@example.com" {
		t.Fatalf("Email = %q", got.Email)
	}
	if got.TokenVersion != 3 {
		t.Fatalf("TokenVersion = %d, want 3", got.TokenVersion)
	}
	if len(got.Roles) != 2 {
		t.Fatalf("Roles = %+v", got.Roles)
	}
	if got.Roles[1].Role != roleslug.Staff || got.Roles[1].BranchID == nil {
		t.Fatalf("staff role = %+v", got.Roles[1])
	}
	if got.Subject != claims.Subject {
		t.Fatalf("Subject = %q, want %q", got.Subject, claims.Subject)
	}

	if _, err := ValidateTokenES256(valid, jwttype.AccessToken, nil); err == nil {
		t.Fatal("nil public key must fail")
	}

	if _, err := ValidateTokenES256(valid, jwttype.RefreshToken, &key.PublicKey); err == nil {
		t.Fatal("token type mismatch must fail")
	}

	hsToken := signToken(t, []byte("secret"), jwt.SigningMethodHS256, newClaims(jwttype.AccessToken))
	if _, err := ValidateTokenES256(hsToken, jwttype.AccessToken, &key.PublicKey); err == nil {
		t.Fatal("non-ES256 token must fail")
	}

	if _, err := ValidateTokenES256("not-a-token", jwttype.AccessToken, &key.PublicKey); err == nil {
		t.Fatal("garbage token must fail")
	}
}

func TestValidateTokenES256AcceptsRefreshTokenWhenExpected(t *testing.T) {
	key := newPrivateKey(t)
	claims := newClaims(jwttype.RefreshToken)

	got, err := ValidateTokenES256(
		signToken(t, key, jwt.SigningMethodES256, claims),
		jwttype.RefreshToken,
		&key.PublicKey,
	)
	if err != nil {
		t.Fatalf("ValidateTokenES256(refresh): %v", err)
	}
	if got.Type != jwttype.RefreshToken {
		t.Fatalf("Type = %q", got.Type)
	}
}

func TestValidateTokenES256RejectsWrongIssuerOrAudience(t *testing.T) {
	key := newPrivateKey(t)

	wrongIssuer := newClaims(jwttype.AccessToken)
	wrongIssuer.Issuer = "another-issuer"
	if _, err := ValidateTokenES256(signToken(t, key, jwt.SigningMethodES256, wrongIssuer), jwttype.AccessToken, &key.PublicKey); err == nil {
		t.Fatal("wrong issuer must fail")
	}

	missingIssuer := newClaims(jwttype.AccessToken)
	missingIssuer.Issuer = ""
	if _, err := ValidateTokenES256(signToken(t, key, jwt.SigningMethodES256, missingIssuer), jwttype.AccessToken, &key.PublicKey); err == nil {
		t.Fatal("missing issuer must fail")
	}

	wrongAudience := newClaims(jwttype.AccessToken)
	wrongAudience.Audience = jwt.ClaimStrings{"another-api"}
	if _, err := ValidateTokenES256(signToken(t, key, jwt.SigningMethodES256, wrongAudience), jwttype.AccessToken, &key.PublicKey); err == nil {
		t.Fatal("wrong audience must fail")
	}

	missingAudience := newClaims(jwttype.AccessToken)
	missingAudience.Audience = nil
	if _, err := ValidateTokenES256(signToken(t, key, jwt.SigningMethodES256, missingAudience), jwttype.AccessToken, &key.PublicKey); err == nil {
		t.Fatal("missing audience must fail")
	}
}

func TestValidateTokenES256HonorsExpectedIssuerAndAudience(t *testing.T) {
	key := newPrivateKey(t)
	claims := newClaims(jwttype.AccessToken)
	claims.Issuer = "custom-issuer"
	claims.Audience = jwt.ClaimStrings{"custom-audience"}
	token := signToken(t, key, jwt.SigningMethodES256, claims)

	if _, err := ValidateTokenES256(token, jwttype.AccessToken, &key.PublicKey); err == nil {
		t.Fatal("default issuer/audience must not match a custom token")
	}
	if _, err := ValidateTokenES256(
		token,
		jwttype.AccessToken,
		&key.PublicKey,
		WithIssuer("custom-issuer"),
		WithAudience("custom-audience"),
	); err != nil {
		t.Fatalf("custom issuer/audience: %v", err)
	}
	if _, err := ValidateTokenES256(token, jwttype.AccessToken, &key.PublicKey, WithIssuer(" ")); err == nil {
		t.Fatal("blank override must fall back to the default issuer")
	}
}

func TestValidateTokenES256RejectsInvalidRoles(t *testing.T) {
	key := newPrivateKey(t)

	cases := []struct {
		name  string
		roles []RoleClaim
	}{
		{"missing roles", nil},
		{"legacy user", []RoleClaim{{Role: roleslug.RoleSlug("USER")}}},
		{"staff without branch", []RoleClaim{{Role: roleslug.Staff}}},
		{"manager with nil branch", []RoleClaim{{Role: roleslug.Manager, BranchID: branchID(uuid.Nil)}}},
		{"guardian with branch", []RoleClaim{{Role: roleslug.Guardian, BranchID: branchID(uuid.New())}}},
		{"admin with branch", []RoleClaim{{Role: roleslug.Admin, BranchID: branchID(uuid.New())}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			claims := newClaims(jwttype.AccessToken)
			claims.Roles = tc.roles
			token := signToken(t, key, jwt.SigningMethodES256, claims)
			if _, err := ValidateTokenES256(token, jwttype.AccessToken, &key.PublicKey); err == nil {
				t.Fatalf("%s must fail", tc.name)
			}
		})
	}
}

func TestLoadECDSAPublicKey(t *testing.T) {
	key := newPrivateKey(t)
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatalf("marshal public key: %v", err)
	}
	dir := t.TempDir()

	validPath := filepath.Join(dir, "public.pem")
	if err := os.WriteFile(validPath, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), 0o600); err != nil {
		t.Fatalf("write key: %v", err)
	}
	loaded, err := LoadECDSAPublicKey(validPath)
	if err != nil || loaded == nil {
		t.Fatalf("LoadECDSAPublicKey = %v, %v", loaded, err)
	}

	if _, err := LoadECDSAPublicKey(filepath.Join(dir, "missing.pem")); err == nil {
		t.Fatal("missing file must fail")
	}

	invalidPEM := filepath.Join(dir, "invalid.pem")
	if err := os.WriteFile(invalidPEM, []byte("not pem"), 0o600); err != nil {
		t.Fatalf("write invalid pem: %v", err)
	}
	if _, err := LoadECDSAPublicKey(invalidPEM); err == nil {
		t.Fatal("invalid PEM must fail")
	}

	badDER := filepath.Join(dir, "bad-der.pem")
	if err := os.WriteFile(badDER, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: []byte("bad")}), 0o600); err != nil {
		t.Fatalf("write bad der: %v", err)
	}
	if _, err := LoadECDSAPublicKey(badDER); err == nil {
		t.Fatal("invalid PKIX must fail")
	}

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	nonECDSA, err := x509.MarshalPKIXPublicKey(&rsaKey.PublicKey)
	if err != nil {
		t.Fatalf("marshal rsa: %v", err)
	}
	rsaPath := filepath.Join(dir, "rsa.pem")
	if err := os.WriteFile(rsaPath, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: nonECDSA}), 0o600); err != nil {
		t.Fatalf("write rsa pem: %v", err)
	}
	if _, err := LoadECDSAPublicKey(rsaPath); err == nil {
		t.Fatal("non-ECDSA key must fail")
	}
}
