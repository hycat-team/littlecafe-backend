package ports

import "testing"

func TestOTPPurposeIsValid(t *testing.T) {
	for _, purpose := range []OTPPurpose{OTPPurposeRegistration, OTPPurposePasswordReset, OTPPurposeGoogleUnlink} {
		if !purpose.IsValid() {
			t.Fatalf("%q must be a valid OTP purpose", purpose)
		}
	}
	if OTPPurpose("").IsValid() || OTPPurpose("unknown").IsValid() {
		t.Fatal("unknown OTP purposes must be invalid")
	}
}
