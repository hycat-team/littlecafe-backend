// Package errors composes the Identity business errors from the shared
// apperror catalog. Each error carries one stable IDENTITY_NNNN code from the
// canonical OpenAPI x-error-codes registry.
package errors

import (
	"net/http"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

// Stable Identity business error codes (contracts/http.md §10).
const (
	CodeEmailAlreadyRegistered       = "IDENTITY_0001"
	CodeRoleBranchInvalid            = "IDENTITY_0002"
	CodeLastAdmin                    = "IDENTITY_0003"
	CodeBranchDisabled               = "IDENTITY_0004"
	CodeGrantConflict                = "IDENTITY_0005"
	CodeGuardianLinkConflict         = "IDENTITY_0006"
	CodeInviteInvalid                = "IDENTITY_0007"
	CodeInviteEmailMismatch          = "IDENTITY_0008"
	CodeGoogleConflict               = "IDENTITY_0009"
	CodeGoogleUnlinkRequiresPassword = "IDENTITY_0010"
	CodeOTPInvalid                   = "IDENTITY_0011"
	CodeInviteNotResendable          = "IDENTITY_0012"
	CodeGuardianPhoneRequired        = "IDENTITY_0013"
	CodeResetTokenInvalid            = "IDENTITY_0014"
)

// Locale keys are kept here so application code never imports the presentation
// bundle; the values mirror presentation/locales/messages.go and the parity is
// asserted by the package test.
const (
	keyEmailAlreadyRegistered       = "identity.error.email_already_registered"
	keyRoleBranchInvalid            = "identity.error.role_branch_invalid"
	keyLastAdmin                    = "identity.error.last_admin"
	keyBranchDisabled               = "identity.error.branch_disabled"
	keyGrantConflict                = "identity.error.grant_conflict"
	keyGuardianLinkConflict         = "identity.error.guardian_link_conflict"
	keyInviteInvalid                = "identity.error.invite_invalid"
	keyInviteEmailMismatch          = "identity.error.invite_email_mismatch"
	keyGoogleConflict               = "identity.error.google_conflict"
	keyGoogleUnlinkRequiresPassword = "identity.error.google_unlink_requires_password"
	keyOTPInvalid                   = "identity.error.otp_invalid"
	keyInviteNotResendable          = "identity.error.invite_not_resendable"
	keyGuardianPhoneRequired        = "identity.error.guardian_phone_required"
	keyResetTokenInvalid            = "identity.error.reset_token_invalid"
	keyCurrentPasswordInvalid       = "identity.error.current_password_invalid"
	keyChildDateOfBirthFuture       = "identity.error.child_dob_future"
)

// NewEmailAlreadyRegistered returns IDENTITY_0001 (409).
func NewEmailAlreadyRegistered() *apperror.Error {
	return businessError(http.StatusConflict, i18n.ErrorTitleConflict, keyEmailAlreadyRegistered, CodeEmailAlreadyRegistered)
}

// NewRoleBranchInvalid returns IDENTITY_0002 (400).
func NewRoleBranchInvalid() *apperror.Error {
	return businessError(http.StatusBadRequest, i18n.ErrorTitleBadRequest, keyRoleBranchInvalid, CodeRoleBranchInvalid)
}

// NewLastAdmin returns IDENTITY_0003 (409).
func NewLastAdmin() *apperror.Error {
	return businessError(http.StatusConflict, i18n.ErrorTitleConflict, keyLastAdmin, CodeLastAdmin)
}

// NewBranchDisabled returns IDENTITY_0004 (409).
func NewBranchDisabled() *apperror.Error {
	return businessError(http.StatusConflict, i18n.ErrorTitleConflict, keyBranchDisabled, CodeBranchDisabled)
}

// NewGrantConflict returns IDENTITY_0005 (409).
func NewGrantConflict() *apperror.Error {
	return businessError(http.StatusConflict, i18n.ErrorTitleConflict, keyGrantConflict, CodeGrantConflict)
}

// NewGuardianLinkConflict returns IDENTITY_0006 (409).
func NewGuardianLinkConflict() *apperror.Error {
	return businessError(http.StatusConflict, i18n.ErrorTitleConflict, keyGuardianLinkConflict, CodeGuardianLinkConflict)
}

// NewInviteInvalid returns IDENTITY_0007 (400).
func NewInviteInvalid() *apperror.Error {
	return businessError(http.StatusBadRequest, i18n.ErrorTitleBadRequest, keyInviteInvalid, CodeInviteInvalid)
}

// NewInviteEmailMismatch returns IDENTITY_0008 (403).
func NewInviteEmailMismatch() *apperror.Error {
	return businessError(http.StatusForbidden, i18n.ErrorTitleForbidden, keyInviteEmailMismatch, CodeInviteEmailMismatch)
}

// NewGoogleConflict returns IDENTITY_0009 (409).
func NewGoogleConflict() *apperror.Error {
	return businessError(http.StatusConflict, i18n.ErrorTitleConflict, keyGoogleConflict, CodeGoogleConflict)
}

// NewGoogleUnlinkRequiresPassword returns IDENTITY_0010 (409).
func NewGoogleUnlinkRequiresPassword() *apperror.Error {
	return businessError(http.StatusConflict, i18n.ErrorTitleConflict, keyGoogleUnlinkRequiresPassword, CodeGoogleUnlinkRequiresPassword)
}

// NewOTPInvalid returns IDENTITY_0011 (400).
func NewOTPInvalid() *apperror.Error {
	return businessError(http.StatusBadRequest, i18n.ErrorTitleBadRequest, keyOTPInvalid, CodeOTPInvalid)
}

// NewInviteNotResendable returns IDENTITY_0012 (409).
func NewInviteNotResendable() *apperror.Error {
	return businessError(http.StatusConflict, i18n.ErrorTitleConflict, keyInviteNotResendable, CodeInviteNotResendable)
}

// NewGuardianPhoneRequired returns IDENTITY_0013 (409).
func NewGuardianPhoneRequired() *apperror.Error {
	return businessError(http.StatusConflict, i18n.ErrorTitleConflict, keyGuardianPhoneRequired, CodeGuardianPhoneRequired)
}

// NewResetTokenInvalid returns IDENTITY_0014 (400).
func NewResetTokenInvalid() *apperror.Error {
	return businessError(http.StatusBadRequest, i18n.ErrorTitleBadRequest, keyResetTokenInvalid, CodeResetTokenInvalid)
}

// NewRegistrationExpired returns 410 when the pending registration or its OTP
// is unknown, already used or expired. The contract assigns no business code to
// this status; the detail reuses the localized OTP-invalid message.
func NewRegistrationExpired() *apperror.Error {
	return businessError(http.StatusGone, i18n.ErrorTitleNotFound, keyOTPInvalid, "")
}

// NewChildDateOfBirthFuture returns a 400 when dateOfBirth is in the future.
func NewChildDateOfBirthFuture() *apperror.Error {
	return businessError(http.StatusBadRequest, i18n.ErrorTitleBadRequest, keyChildDateOfBirthFuture, "")
}

// NewCurrentPasswordInvalid returns a 400 when the supplied current password is
// wrong. The contract assigns no business code to this status.
func NewCurrentPasswordInvalid() *apperror.Error {
	return businessError(http.StatusBadRequest, i18n.ErrorTitleBadRequest, keyCurrentPasswordInvalid, "")
}

func businessError(status int, titleKey, messageKey, code string) *apperror.Error {
	return apperror.New(status, titleKey, messageKey).WithCode(code)
}
