package security

import "testing"

func TestArgon2idPasswordHasher(t *testing.T) {
	hasher := NewPasswordHasher()
	hash, err := hasher.Hash("Str0ng-Pass!")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if hash == "Str0ng-Pass!" || len(hash) < 20 {
		t.Fatalf("hash = %q", hash)
	}
	if !hasher.Verify(hash, "Str0ng-Pass!") {
		t.Fatal("the correct password must verify")
	}
	if hasher.Verify(hash, "wrong-password") {
		t.Fatal("a wrong password must not verify")
	}

	second, err := hasher.Hash("Str0ng-Pass!")
	if err != nil {
		t.Fatalf("second Hash: %v", err)
	}
	if second == hash {
		t.Fatal("hashes must use a random salt")
	}
}
