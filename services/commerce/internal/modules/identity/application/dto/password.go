package dto

// ForgotPasswordRequest starts the password-reset OTP flow. The response never
// reveals whether the email belongs to an ACTIVE account.
type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

// ConfirmForgotPasswordOTPRequest verifies the reset OTP and returns a one-time
// reset token.
type ConfirmForgotPasswordOTPRequest struct {
	Email   string `json:"email"`
	OTPCode string `json:"otpCode"`
}

// ResendForgotPasswordOTPRequest requests a fresh reset OTP inside the cooldown
// rules.
type ResendForgotPasswordOTPRequest struct {
	Email string `json:"email"`
}

// ResetTokenResponse is the one-time password-reset token and its TTL.
type ResetTokenResponse struct {
	ResetToken       string `json:"resetToken"`
	ExpiresInSeconds int    `json:"expiresInSeconds"`
}

// ResetPasswordRequest consumes a reset token and sets a new password.
type ResetPasswordRequest struct {
	ResetToken       string `json:"resetToken"`
	NewPassword      string `json:"newPassword"`
	LogoutAllDevices bool   `json:"logoutAllDevices"`
}

// ChangePasswordRequest changes the password of the authenticated account.
type ChangePasswordRequest struct {
	CurrentPassword  *string `json:"currentPassword,omitempty"`
	NewPassword      string  `json:"newPassword"`
	LogoutAllDevices bool    `json:"logoutAllDevices"`
}
