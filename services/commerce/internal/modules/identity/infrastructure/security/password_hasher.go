package security

import (
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security/passwordutils"
)

// Argon2idPasswordHasher adapts the existing Argon2id utility to the
// application PasswordHasher port. Argon2id is the only password algorithm
// allowed by the constitution.
type Argon2idPasswordHasher struct{}

// NewPasswordHasher builds the Argon2id password adapter.
func NewPasswordHasher() ports.PasswordHasher {
	return Argon2idPasswordHasher{}
}

// Hash returns a salted Argon2id encoded hash.
func (Argon2idPasswordHasher) Hash(password string) (string, error) {
	return passwordutils.Hash(password)
}

// Verify compares password against the encoded Argon2id hash in constant time.
func (Argon2idPasswordHasher) Verify(encodedHash, password string) bool {
	return passwordutils.Verify(encodedHash, password)
}

var _ ports.PasswordHasher = Argon2idPasswordHasher{}
