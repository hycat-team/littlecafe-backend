package errors

import (
	"testing"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/locales"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
)

func TestBusinessErrorCodes(t *testing.T) {
	tests := []struct {
		name      string
		err       *apperror.Error
		code      string
		status    int
		message   string
		localeKey string
	}{
		{"email registered", NewEmailAlreadyRegistered(), CodeEmailAlreadyRegistered, 409, keyEmailAlreadyRegistered, locales.ErrorEmailAlreadyRegistered},
		{"role branch", NewRoleBranchInvalid(), CodeRoleBranchInvalid, 400, keyRoleBranchInvalid, locales.ErrorRoleBranchInvalid},
		{"last admin", NewLastAdmin(), CodeLastAdmin, 409, keyLastAdmin, locales.ErrorLastAdmin},
		{"branch disabled", NewBranchDisabled(), CodeBranchDisabled, 409, keyBranchDisabled, locales.ErrorBranchDisabled},
		{"grant conflict", NewGrantConflict(), CodeGrantConflict, 409, keyGrantConflict, locales.ErrorGrantConflict},
		{"guardian link", NewGuardianLinkConflict(), CodeGuardianLinkConflict, 409, keyGuardianLinkConflict, locales.ErrorGuardianLinkConflict},
		{"invite invalid", NewInviteInvalid(), CodeInviteInvalid, 400, keyInviteInvalid, locales.ErrorInviteInvalid},
		{"invite email", NewInviteEmailMismatch(), CodeInviteEmailMismatch, 403, keyInviteEmailMismatch, locales.ErrorInviteEmailMismatch},
		{"google conflict", NewGoogleConflict(), CodeGoogleConflict, 409, keyGoogleConflict, locales.ErrorGoogleConflict},
		{"google unlink", NewGoogleUnlinkRequiresPassword(), CodeGoogleUnlinkRequiresPassword, 409, keyGoogleUnlinkRequiresPassword, locales.ErrorGoogleUnlinkRequiresPassword},
		{"otp invalid", NewOTPInvalid(), CodeOTPInvalid, 400, keyOTPInvalid, locales.ErrorOTPInvalid},
		{"invite resend", NewInviteNotResendable(), CodeInviteNotResendable, 409, keyInviteNotResendable, locales.ErrorInviteNotResendable},
		{"guardian phone", NewGuardianPhoneRequired(), CodeGuardianPhoneRequired, 409, keyGuardianPhoneRequired, locales.ErrorGuardianPhoneRequired},
		{"reset token", NewResetTokenInvalid(), CodeResetTokenInvalid, 400, keyResetTokenInvalid, locales.ErrorResetTokenInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Code != tt.code {
				t.Fatalf("Code = %q, want %q", tt.err.Code, tt.code)
			}
			if tt.err.Status != tt.status {
				t.Fatalf("Status = %d, want %d", tt.err.Status, tt.status)
			}
			if tt.err.MessageKey != tt.message {
				t.Fatalf("MessageKey = %q, want %q", tt.err.MessageKey, tt.message)
			}
			if tt.message != tt.localeKey {
				t.Fatalf("application key %q does not match presentation key %q", tt.message, tt.localeKey)
			}
			if tt.err.TitleKey == "" {
				t.Fatal("TitleKey must be set")
			}
		})
	}
}
