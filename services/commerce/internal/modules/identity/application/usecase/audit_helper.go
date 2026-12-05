package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// Identity audit actions. They follow the existing action naming pattern
// (identity.<resource>.<verb>) and are persisted without PII or credentials.
const (
	auditActionRegistrationRequest   = "identity.registration.request"
	auditActionRegistrationConfirm   = "identity.registration.confirm"
	auditActionLogin                 = "identity.login"
	auditActionGoogleLink            = "identity.google.link"
	auditActionGoogleUnlinkRequest   = "identity.google.unlink.request"
	auditActionGoogleUnlinkConfirm   = "identity.google.unlink.confirm"
	auditActionSessionRefreshReuse   = "identity.session.refresh_reuse"
	auditActionSessionLogoutAll      = "identity.session.logout_all"
	auditActionRoleGranted           = "identity.role_grant.create"
	auditActionRoleRevoked           = "identity.role_grant.revoke"
	auditActionBranchCreated         = "identity.branch.create"
	auditActionBranchUpdated         = "identity.branch.update"
	auditActionBranchDisabled        = "identity.branch.disable"
	auditActionBranchEnabled         = "identity.branch.enable"
	auditActionChildCreated          = "identity.child.create"
	auditActionGuardianLinkCreated   = "identity.guardian_link.create"
	auditActionGuardianLinkRevoked   = "identity.guardian_link.revoke"
	auditActionAccountInviteCreate   = "identity.account_invite.create"
	auditActionAccountInviteAccept   = "identity.account_invite.accept"
	auditActionAccountInviteRevoke   = "identity.account_invite.revoke"
	auditActionAccountInviteResend   = "identity.account_invite.resend"
	auditActionAccountDisabled       = "identity.account.disable"
	auditActionAccountEnabled        = "identity.account.enable"
	auditActionAccountRevokeSessions = "identity.account.revoke_sessions"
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

// roleGranted records a direct grant. Account email is never written; IDs and
// the role/branch pair are enough for the audit trail.
func (h *auditHelper) roleGranted(ctx context.Context, actorID, accountID, grantID uuid.UUID, role roleslug.RoleSlug, branchID *uuid.UUID) error {
	detail := map[string]any{"role": string(role), "grantId": grantID.String()}
	if branchID != nil {
		detail["branchId"] = branchID.String()
	}
	return h.record(ctx, actorID.String(), auditActionRoleGranted, "role_grant", grantID, detail)
}

// roleRevoked records a revoke. The target is the grant, the actor is the
// operator, and accountId is included so the affected account is traceable
// without email.
func (h *auditHelper) roleRevoked(ctx context.Context, actorID, accountID, grantID uuid.UUID, role roleslug.RoleSlug, branchID *uuid.UUID, reason *string) error {
	detail := map[string]any{"role": string(role), "accountId": accountID.String()}
	if branchID != nil {
		detail["branchId"] = branchID.String()
	}
	if reason != nil && *reason != "" {
		detail["reason"] = *reason
	}
	return h.record(ctx, actorID.String(), auditActionRoleRevoked, "role_grant", grantID, detail)
}

func (h *auditHelper) branchCreated(ctx context.Context, actorID, branchID uuid.UUID, code string) error {
	return h.record(ctx, actorID.String(), auditActionBranchCreated, "branch", branchID, map[string]any{"code": code})
}

func (h *auditHelper) branchUpdated(ctx context.Context, actorID, branchID uuid.UUID) error {
	return h.record(ctx, actorID.String(), auditActionBranchUpdated, "branch", branchID, nil)
}

func (h *auditHelper) branchDisabled(ctx context.Context, actorID, branchID uuid.UUID, reason *string) error {
	detail := map[string]any{}
	if reason != nil && *reason != "" {
		detail["reason"] = *reason
	}
	return h.record(ctx, actorID.String(), auditActionBranchDisabled, "branch", branchID, detail)
}

func (h *auditHelper) branchEnabled(ctx context.Context, actorID, branchID uuid.UUID) error {
	return h.record(ctx, actorID.String(), auditActionBranchEnabled, "branch", branchID, nil)
}

func (h *auditHelper) accountDisabled(ctx context.Context, actorID, accountID uuid.UUID) error {
	return h.record(ctx, actorID.String(), auditActionAccountDisabled, "account", accountID, nil)
}

func (h *auditHelper) accountEnabled(ctx context.Context, actorID, accountID uuid.UUID) error {
	return h.record(ctx, actorID.String(), auditActionAccountEnabled, "account", accountID, nil)
}

func (h *auditHelper) accountSessionsRevoked(ctx context.Context, actorID, accountID uuid.UUID) error {
	return h.record(ctx, actorID.String(), auditActionAccountRevokeSessions, "account", accountID, nil)
}

func (h *auditHelper) accountInviteCreated(ctx context.Context, actorID, inviteID uuid.UUID, role roleslug.RoleSlug, branchID uuid.UUID) error {
	return h.record(ctx, actorID.String(), auditActionAccountInviteCreate, "account_invite", inviteID, map[string]any{
		"role":     string(role),
		"branchId": branchID.String(),
	})
}

func (h *auditHelper) accountInviteAccepted(ctx context.Context, actorID, inviteID, accountID uuid.UUID) error {
	return h.record(ctx, actorID.String(), auditActionAccountInviteAccept, "account_invite", inviteID, map[string]any{
		"accountId": accountID.String(),
	})
}

func (h *auditHelper) accountInviteRevoked(ctx context.Context, actorID, inviteID uuid.UUID) error {
	return h.record(ctx, actorID.String(), auditActionAccountInviteRevoke, "account_invite", inviteID, nil)
}

func (h *auditHelper) accountInviteResent(ctx context.Context, actorID, inviteID uuid.UUID, expiresAt time.Time) error {
	return h.record(ctx, actorID.String(), auditActionAccountInviteResend, "account_invite", inviteID, map[string]any{
		"expiresAt": expiresAt,
	})
}

func (h *auditHelper) childCreated(ctx context.Context, guardianID, childID, linkID uuid.UUID) error {
	return h.record(ctx, guardianID.String(), auditActionChildCreated, "child", childID, map[string]any{
		"guardianId": guardianID.String(),
		"linkId":     linkID.String(),
	})
}

func (h *auditHelper) guardianLinkCreated(ctx context.Context, guardianID, childID, linkID uuid.UUID) error {
	return h.record(ctx, guardianID.String(), auditActionGuardianLinkCreated, "guardian_link", linkID, map[string]any{
		"guardianId": guardianID.String(),
		"childId":    childID.String(),
	})
}

func (h *auditHelper) guardianLinkRevoked(ctx context.Context, actorID, childID, linkID uuid.UUID) error {
	return h.record(ctx, actorID.String(), auditActionGuardianLinkRevoked, "guardian_link", linkID, map[string]any{
		"childId": childID.String(),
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
