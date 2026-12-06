package main

import (
	"strings"
	"testing"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security/passwordutils"
)

func TestHashPassword(t *testing.T) {
	hash, err := hashPassword("secret")
	if err != nil {
		t.Fatalf("hashPassword: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=65536,t=3,p=2$") {
		t.Fatalf("hash = %q, want the application Argon2id parameters", hash)
	}
	if !passwordutils.Verify(hash, "secret") {
		t.Fatal("generated hash does not verify the original password")
	}
}

func TestHashPasswordRequiresValue(t *testing.T) {
	if _, err := hashPassword(""); err == nil {
		t.Fatal("expected an error for an empty password")
	}
}
