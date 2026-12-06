// Package locales owns the Identity module's client-facing message bundle.
// Keys are merged into the shared i18n catalog at bootstrap so Identity handlers
// keep using the same localization path as every other client-facing message.
package locales

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

//go:embed vi.json en.json
var bundleFS embed.FS

// Identity business error keys. Each key maps to a registered code in
// littlecafe-docs/api/error-codes.md.
const (
	ErrorEmailAlreadyRegistered       = "identity.error.email_already_registered"
	ErrorRoleBranchInvalid            = "identity.error.role_branch_invalid"
	ErrorLastAdmin                    = "identity.error.last_admin"
	ErrorBranchDisabled               = "identity.error.branch_disabled"
	ErrorGrantConflict                = "identity.error.grant_conflict"
	ErrorGuardianLinkConflict         = "identity.error.guardian_link_conflict"
	ErrorInviteInvalid                = "identity.error.invite_invalid"
	ErrorInviteEmailMismatch          = "identity.error.invite_email_mismatch"
	ErrorGoogleConflict               = "identity.error.google_conflict"
	ErrorGoogleUnlinkRequiresPassword = "identity.error.google_unlink_requires_password"
	ErrorOTPInvalid                   = "identity.error.otp_invalid"
	ErrorInviteNotResendable          = "identity.error.invite_not_resendable"
	ErrorGuardianPhoneRequired        = "identity.error.guardian_phone_required"
	ErrorResetTokenInvalid            = "identity.error.reset_token_invalid"
	ErrorCurrentPasswordInvalid       = "identity.error.current_password_invalid"
	ErrorChildDateOfBirthFuture       = "identity.error.child_dob_future"

	SuccessRegistrationAccepted      = "identity.success.registration_accepted"
	SuccessRegistrationStatus        = "identity.success.registration_status"
	SuccessOTPConfirmed              = "identity.success.otp_confirmed"
	SuccessLogin                     = "identity.success.login"
	SuccessSessionRefreshed          = "identity.success.session_refreshed"
	SuccessPasswordResetRequested    = "identity.success.password_reset_requested"
	SuccessPasswordResetOTPConfirmed = "identity.success.password_reset_otp_confirmed"
	SuccessPasswordReset             = "identity.success.password_reset"
	SuccessPasswordChanged           = "identity.success.password_changed"
	SuccessRoleGranted               = "identity.success.role_granted"
	SuccessRoleRevoked               = "identity.success.role_revoked"
	SuccessRoleGrants                = "identity.success.role_grants"
	SuccessBranchCreated             = "identity.success.branch_created"
	SuccessBranchUpdated             = "identity.success.branch_updated"
	SuccessBranchDisabled            = "identity.success.branch_disabled"
	SuccessBranchEnabled             = "identity.success.branch_enabled"
	SuccessBranches                  = "identity.success.branches"
	SuccessBranch                    = "identity.success.branch"
	SuccessChildren                  = "identity.success.children"
	SuccessChild                     = "identity.success.child"
	SuccessChildCreated              = "identity.success.child_created"
	SuccessChildUpdated              = "identity.success.child_updated"
	SuccessGuardianInviteCreated     = "identity.success.guardian_invite_created"
	SuccessGuardianInviteAccepted    = "identity.success.guardian_invite_accepted"
	SuccessGuardianLinkRevoked       = "identity.success.guardian_link_revoked"
	SuccessAccountInvites            = "identity.success.account_invites"
	SuccessAccountInviteCreated      = "identity.success.account_invite_created"
	SuccessAccountInviteRevoked      = "identity.success.account_invite_revoked"
	SuccessAccountInviteResent       = "identity.success.account_invite_resent"
	SuccessAccountInviteAccepted     = "identity.success.account_invite_accepted"
	SuccessAccounts                  = "identity.success.accounts"
	SuccessAccount                   = "identity.success.account"
	SuccessAccountDisabled           = "identity.success.account_disabled"
	SuccessAccountEnabled            = "identity.success.account_enabled"
	SuccessAccountSessionsRevoked    = "identity.success.account_sessions_revoked"
	SuccessGoogleLinked              = "identity.success.google_linked"
	SuccessGoogleUnlinkRequested     = "identity.success.google_unlink_requested"
	SuccessGoogleUnlinked            = "identity.success.google_unlinked"
	SuccessProfileUpdated            = "identity.success.profile_updated"
)

// Bundle is the message set for one locale.
type Bundle map[string]string

// Load decodes the embedded bundle for loc.
func Load(loc i18n.Locale) (Bundle, error) {
	loc = i18n.Normalize(loc)
	raw, err := bundleFS.ReadFile(string(loc) + ".json")
	if err != nil {
		return nil, fmt.Errorf("identity locales: read %s bundle: %w", loc, err)
	}

	bundle := make(Bundle)
	if err := json.Unmarshal(raw, &bundle); err != nil {
		return nil, fmt.Errorf("identity locales: decode %s bundle: %w", loc, err)
	}
	return bundle, nil
}

// Register merges both Identity locale bundles into catalog and verifies key
// parity. It returns an error instead of letting the first request discover a
// missing translation.
func Register(catalog *i18n.Catalog) error {
	if catalog == nil {
		return errors.New("identity locales: catalog is nil")
	}

	for _, loc := range []i18n.Locale{i18n.VI, i18n.EN} {
		bundle, err := Load(loc)
		if err != nil {
			return err
		}
		catalog.Register(loc, bundle)
	}

	if err := catalog.Validate(); err != nil {
		return fmt.Errorf("identity locales: %w", err)
	}
	return nil
}

// MustRegisterDefault registers the Identity bundle into the process-wide
// catalog and panics when the bundle is inconsistent.
func MustRegisterDefault() {
	if err := Register(i18n.Default()); err != nil {
		panic(err)
	}
}
