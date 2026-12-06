package ports

// PasswordHasher hashes and verifies local account passwords. The application
// layer never sees the hashing algorithm; the adapter owns Argon2id parameters.
type PasswordHasher interface {
	Hash(password string) (encodedHash string, err error)
	Verify(encodedHash, password string) bool
}
