package security_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security/tokenutils"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/jwttype"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/jwtutils"
)

// Contract tests for the token service live next to the implementation and
// exercise it through ports.TokenService.
func TestTokenServiceAccessTokenRoundTrip(t *testing.T) {
	key := generateKey(t)
	service, err := security.NewTokenService(security.TokenServiceOptions{
		PrivateKey:      key,
		Issuer:          "littlecafe",
		Audience:        "littlecafe-api",
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
	})
	if err != nil {
		t.Fatalf("NewTokenService: %v", err)
	}

	accountID := uuid.New()
	branchID := uuid.New()
	before := time.Now().UTC()
	issued, err := service.SignAccessToken(ports.AccessTokenInput{
		AccountID: accountID,
		Email:     "guardian@example.com",
		Roles: []jwtutils.RoleClaim{
			{Role: roleslug.Guardian},
			{Role: roleslug.Staff, BranchID: &branchID},
		},
		TokenVersion: 42,
	})
	if err != nil {
		t.Fatalf("SignAccessToken: %v", err)
	}
	if issued.Token == "" || issued.JTI == "" || issued.ExpiresIn != 15*time.Minute {
		t.Fatalf("issued token = %+v", issued)
	}
	if issued.ExpiresAt.Before(before.Add(14*time.Minute)) || issued.ExpiresAt.After(before.Add(16*time.Minute)) {
		t.Fatalf("ExpiresAt = %v, want about 15 minutes after %v", issued.ExpiresAt, before)
	}

	claims, err := jwtutils.ValidateTokenES256(
		issued.Token,
		jwttype.AccessToken,
		&key.PublicKey,
		jwtutils.WithIssuer("littlecafe"),
		jwtutils.WithAudience("littlecafe-api"),
	)
	if err != nil {
		t.Fatalf("ValidateTokenES256: %v", err)
	}
	if claims.Subject != accountID.String() ||
		claims.Email != "guardian@example.com" ||
		claims.TokenVersion != 42 ||
		claims.Type != jwttype.AccessToken ||
		claims.ID != issued.JTI {
		t.Fatalf("claims = %+v", claims)
	}
	if len(claims.Roles) != 2 ||
		claims.Roles[0].Role != roleslug.Guardian ||
		claims.Roles[1].Role != roleslug.Staff ||
		claims.Roles[1].BranchID == nil || *claims.Roles[1].BranchID != branchID {
		t.Fatalf("Roles = %+v", claims.Roles)
	}
	if _, err := jwtutils.ValidateTokenES256(issued.Token, jwttype.RefreshToken, &key.PublicKey); err == nil {
		t.Fatal("a token type mismatch must be rejected")
	}
	if _, err := service.SignAccessToken(ports.AccessTokenInput{AccountID: uuid.New()}); err == nil {
		t.Fatal("SignAccessToken must reject an empty role set")
	}
}

func TestTokenServiceRefreshToken(t *testing.T) {
	key := generateKey(t)
	service, err := security.NewTokenService(security.TokenServiceOptions{
		PrivateKey:      key,
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
	})
	if err != nil {
		t.Fatalf("NewTokenService: %v", err)
	}

	before := time.Now().UTC()
	first, err := service.NewRefreshToken()
	if err != nil {
		t.Fatalf("NewRefreshToken: %v", err)
	}
	second, err := service.NewRefreshToken()
	if err != nil {
		t.Fatalf("NewRefreshToken: %v", err)
	}
	if first.Token == "" || first.Digest == "" || first.Token == second.Token || first.Digest == second.Digest {
		t.Fatalf("refresh tokens must be unique: %+v / %+v", first, second)
	}
	if first.Digest != tokenutils.Digest(first.Token) {
		t.Fatal("Digest must be the SHA-256 of the plain token")
	}
	if first.ExpiresIn != 30*24*time.Hour {
		t.Fatalf("ExpiresIn = %v", first.ExpiresIn)
	}
	if first.ExpiresAt.Before(before.Add(29*24*time.Hour)) || first.ExpiresAt.After(before.Add(31*24*time.Hour)) {
		t.Fatalf("ExpiresAt = %v, want about 30 days after %v", first.ExpiresAt, before)
	}
}

func TestTokenServiceRejectsInvalidOptions(t *testing.T) {
	key := generateKey(t)
	tests := []struct {
		name string
		opts security.TokenServiceOptions
	}{
		{"missing key", security.TokenServiceOptions{AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour}},
		{"access ttl", security.TokenServiceOptions{PrivateKey: key, RefreshTokenTTL: time.Hour}},
		{"refresh ttl", security.TokenServiceOptions{PrivateKey: key, AccessTokenTTL: time.Minute}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := security.NewTokenService(tt.opts); err == nil {
				t.Fatal("NewTokenService must reject invalid options")
			}
		})
	}
}

func TestLoadECDSAPrivateKey(t *testing.T) {
	key := generateKey(t)
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal PKCS#8: %v", err)
	}
	sec1, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatalf("marshal SEC1: %v", err)
	}

	dir := t.TempDir()
	paths := map[string]string{
		"pkcs8": writePEM(t, dir, "pkcs8.pem", "PRIVATE KEY", pkcs8),
		"sec1":  writePEM(t, dir, "sec1.pem", "EC PRIVATE KEY", sec1),
	}
	for name, path := range paths {
		got, err := security.LoadECDSAPrivateKey(path)
		if err != nil {
			t.Fatalf("%s: LoadECDSAPrivateKey: %v", name, err)
		}
		if !got.Equal(key) {
			t.Fatalf("%s: loaded key does not match generated key", name)
		}
	}
}

func generateKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	return key
}

func writePEM(t *testing.T, dir, name, blockType string, der []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	data := pem.EncodeToMemory(&pem.Block{Type: blockType, Bytes: der})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}
