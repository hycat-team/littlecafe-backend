package usecase

import (
	"context"

	"github.com/google/uuid"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// Identity audit actions. They follow the existing action naming pattern
// (identity.<resource>.<verb>) and are persisted without PII or credentials.
const (
	auditActionRegistrationRequest = "identity.registration.request"
	auditActionRegistrationConfirm = "identity.registration.confirm"
	auditActionLogin               = "identity.login"
	auditActionGoogleLink          = "identity.google.link"
	auditActionGoogleUnlinkRequest = "identity.google.unlink.request"
	auditActionGoogleUnlinkConfirm = "identity.google.unlink.confirm"
	auditActionSessionRefreshReuse = "identity.session.refresh_reuse"
	auditActionSessionLogoutAll    = "identity.session.logout_all"
)

// auditHelper writes Identity audit entries. It is transaction-aware through
// the shared Recorder: a unit-of-work transaction on ctx commits or rolls back
// the audit row together with the business mutation.
type auditHelper struct {
	recorder appaudit.Recorder
}

func newAuditHelper(recorder appaudit.Recorder) *auditHelper {
	return &auditHelper{recorder: recorder}
}

// registrationRequested records a register or resend request. A guest has no
// account, so the actor is empty and the target is the pending registration.
func (h *auditHelper) registrationRequested(ctx context.Context, registrationID uuid.UUID, resend bool) error {
	return h.record(ctx, "", auditActionRegistrationRequest, "registration", registrationID, map[string]any{
		"resend": resend,
	})
}

// registrationConfirmed records the account created by a confirmed OTP. The
// new account is both actor and target; the detail stays limited to IDs/role.
func (h *auditHelper) registrationConfirmed(ctx context.Context, registrationID, accountID uuid.UUID) error {
	return h.record(ctx, accountID.String(), auditActionRegistrationConfirm, "account", accountID, map[string]any{
		"registrationId": registrationID.String(),
		"role":           string(roleslug.Guardian),
	})
}

// login records a successful password login. The account is both actor and
// target; no email, phone, password or token ever reaches the audit detail.
func (h *auditHelper) login(ctx context.Context, accountID uuid.UUID) error {
	return h.loginWithMethod(ctx, accountID, "password")
}

func (h *auditHelper) loginWithMethod(ctx context.Context, accountID uuid.UUID, method string) error {
	return h.record(ctx, accountID.String(), auditActionLogin, "account", accountID, map[string]any{
		"method": method,
	})
}

func (h *auditHelper) googleLinked(ctx context.Context, accountID uuid.UUID) error {
	return h.record(ctx, accountID.String(), auditActionGoogleLink, "account", accountID, map[string]any{
		"provider": "GOOGLE",
	})
}

func (h *auditHelper) googleUnlinkRequested(ctx context.Context, accountID uuid.UUID) error {
	return h.record(ctx, accountID.String(), auditActionGoogleUnlinkRequest, "account", accountID, map[string]any{
		"provider": "GOOGLE",
	})
}

func (h *auditHelper) googleUnlinkConfirmed(ctx context.Context, accountID uuid.UUID) error {
	return h.record(ctx, accountID.String(), auditActionGoogleUnlinkConfirm, "account", accountID, map[string]any{
		"provider": "GOOGLE",
	})
}

// refreshReuse records reuse of a rotated refresh token. The family id is the
// target because the reused row itself is already rotated; no token or digest
// is written to audit.
func (h *auditHelper) refreshReuse(ctx context.Context, accountID, familyID uuid.UUID) error {
	return h.record(ctx, accountID.String(), auditActionSessionRefreshReuse, "session", familyID, map[string]any{
		"familyId": familyID.String(),
	})
}

// logoutAll records a full session revocation with the new token version.
func (h *auditHelper) logoutAll(ctx context.Context, accountID uuid.UUID, tokenVersion int64) error {
	return h.record(ctx, accountID.String(), auditActionSessionLogoutAll, "account", accountID, map[string]any{
		"tokenVersion": tokenVersion,
	})
}

func (h *auditHelper) record(ctx context.Context, actorID, action, targetType string, targetID uuid.UUID, detail map[string]any) error {
	return h.recorder.Record(ctx, appaudit.Entry{
		ActorID:    actorID,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID.String(),
		Detail:     detail,
	})
}
