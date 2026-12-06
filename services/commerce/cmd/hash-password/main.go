// Command hash-password prints an Argon2id hash for the PASS value.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security/passwordutils"
)

func main() {
	hash, err := hashPassword(os.Getenv("PASS"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "hash-password:", err)
		os.Exit(1)
	}
	fmt.Println(hash)
}

func hashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("PASS is required")
	}
	hash, err := passwordutils.Hash(password)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return hash, nil
}
