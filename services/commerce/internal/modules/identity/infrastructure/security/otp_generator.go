package security

import (
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
)

// CryptoOTPGenerator creates numeric one-time codes from crypto/rand.
type CryptoOTPGenerator struct{}

// NewOTPGenerator builds the cryptographically secure OTP generator.
func NewOTPGenerator() ports.OTPGenerator {
	return CryptoOTPGenerator{}
}

// Generate returns a uniformly random decimal code of the requested length.
func (CryptoOTPGenerator) Generate(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("identity: otp length must be positive (got %d)", length)
	}
	digits := make([]byte, length)
	ten := big.NewInt(10)
	for i := range digits {
		value, err := rand.Int(rand.Reader, ten)
		if err != nil {
			return "", fmt.Errorf("identity: generate otp digit: %w", err)
		}
		digits[i] = byte('0' + value.Int64())
	}
	return string(digits), nil
}

var _ ports.OTPGenerator = CryptoOTPGenerator{}
