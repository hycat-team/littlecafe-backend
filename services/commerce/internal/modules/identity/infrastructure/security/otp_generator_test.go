package security

import (
	"strings"
	"testing"
)

func TestCryptoOTPGenerator(t *testing.T) {
	generator := NewOTPGenerator()
	code, err := generator.Generate(6)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(code) != 6 {
		t.Fatalf("length = %d, want 6", len(code))
	}
	if strings.Trim(code, "0123456789") != "" {
		t.Fatalf("code = %q, want digits only", code)
	}

	if _, err := generator.Generate(0); err == nil {
		t.Fatal("Generate(0) must fail")
	}
	if _, err := generator.Generate(-1); err == nil {
		t.Fatal("Generate(-1) must fail")
	}
}
