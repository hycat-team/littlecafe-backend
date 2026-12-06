package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	identityerrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/id"
)

const eventTypeAccountInviteCreated = "identity.account_invite.created"

var invitePhonePattern = regexp.MustCompile(`^\+?[0-9]{9,15}$`)

type accountInvitePayload struct {
	InviteID  uuid.UUID `json:"inviteId"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
	Role      string    `json:"role"`
	BranchID  uuid.UUID `json:"branchId"`
	InvitedBy uuid.UUID `json:"invitedBy"`
}

// AccountInviteUseCaseDeps is the explicit dependency set of Staff/Manager
// invites.
type AccountInviteUseCaseDeps struct {
	UnitOfWork     sharedrepos.IUnitOfWork
	Accounts       repositories.AccountRepository
	RoleGrants     repositories.RoleGrantRepository
	Branches       repositories.BranchRepository
	Invites        repositories.AccountInviteRepository
	InviteTokens   ports.AccountInviteTokenStore
	Cooldowns      ports.CooldownStore
	Invalidator    ports.AuthStateInvalidator
	Passwords      ports.PasswordHasher
	Outbox         sharedrepos.OutboxRepository
	Audit          appaudit.Recorder
	InviteTTL      time.Duration
	ResendCooldown time.Duration
	Producer       string
	Now            func() time.Time
}

// AccountInviteUseCase implements invite create/list/revoke/resend/accept.
type AccountInviteUseCase struct {
	uow            sharedrepos.IUnitOfWork
	accounts       repositories.AccountRepository
	roleGrants     repositories.RoleGrantRepository
	branches       repositories.BranchRepository
	invites        repositories.AccountInviteRepository
	inviteTokens   ports.AccountInviteTokenStore
	cooldowns      ports.CooldownStore
	invalidator    ports.AuthStateInvalidator
	passwords      ports.PasswordHasher
	outbox         sharedrepos.OutboxRepository
	audit          *auditHelper
	inviteTTL      time.Duration
	resendCooldown time.Duration
	producer       string
	now            func() time.Time
}

// NewAccountInviteUseCase validates the dependency set.
func NewAccountInviteUseCase(deps AccountInviteUseCaseDeps) (*AccountInviteUseCase, error) {
	switch {
	case deps.UnitOfWork == nil:
		return nil, errors.New("identity: account invite use case requires a unit of work")
	case deps.Accounts == nil:
		return nil, errors.New("identity: account invite use case requires an account repository")
	case deps.RoleGrants == nil:
		return nil, errors.New("identity: account invite use case requires a role grant repository")
	case deps.Branches == nil:
		return nil, errors.New("identity: account invite use case requires a branch repository")
	case deps.Invites == nil:
		return nil, errors.New("identity: account invite use case requires an invite repository")
	case deps.InviteTokens == nil:
		return nil, errors.New("identity: account invite use case requires an invite token store")
	case deps.Cooldowns == nil:
		return nil, errors.New("identity: account invite use case requires a cooldown store")
	case deps.Passwords == nil:
		return nil, errors.New("identity: account invite use case requires a password hasher")
	case deps.Outbox == nil:
		return nil, errors.New("identity: account invite use case requires an outbox repository")
	case deps.Audit == nil:
		return nil, errors.New("identity: account invite use case requires an audit recorder")
	case deps.InviteTTL <= 0:
		return nil, errors.New("identity: account invite use case requires a positive invite TTL")
	}
	producer := strings.TrimSpace(deps.Producer)
	if producer == "" {
		producer = defaultEventProducer
	}
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &AccountInviteUseCase{
		uow:            deps.UnitOfWork,
		accounts:       deps.Accounts,
		roleGrants:     deps.RoleGrants,
		branches:       deps.Branches,
		invites:        deps.Invites,
		inviteTokens:   deps.InviteTokens,
		cooldowns:      deps.Cooldowns,
		invalidator:    deps.Invalidator,
		passwords:      deps.Passwords,
		outbox:         deps.Outbox,
		audit:          newAuditHelper(deps.Audit),
		inviteTTL:      deps.InviteTTL,
		resendCooldown: deps.ResendCooldown,
		producer:       producer,
		now:            now,
	}, nil
}

// Create issues a 72-hour invite and writes the email event in the same
// transaction.
func (uc *AccountInviteUseCase) Create(ctx context.Context, actor Actor, req identitydto.CreateAccountInviteRequest) (*identitydto.AccountInviteView, error) {
	role := req.Role
	if role != roleslug.Staff && role != roleslug.Manager {
		return nil, identityerrors.NewRoleBranchInvalid()
	}
	branch, err := uc.activeBranch(ctx, req.BranchID)
	if err != nil {
		return nil, err
	}
	if err := uc.authorizeCreate(ctx, actor, role, req.BranchID); err != nil {
		return nil, err
	}

	token, err := id.New()
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	plain := token.String()
	now := uc.now()
	invite, err := entities.NewAccountInvite(normalizeEmail(req.Email), role, req.BranchID, actor.AccountID, inviteTokenDigest(plain), now.Add(uc.inviteTTL))
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := uc.inviteTokens.Save(ctx, invite.ID, plain, uc.inviteTTL); err != nil {
		return nil, apperror.Wrap(err)
	}
	if uc.resendCooldown > 0 {
		_ = uc.cooldowns.Start(ctx, "account_invite:"+invite.ID.String(), uc.resendCooldown)
	}

	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if createErr := uc.invites.Create(txCtx, invite); createErr != nil {
			return createErr
		}
		if auditErr := uc.audit.accountInviteCreated(txCtx, actor.AccountID, invite.ID, role, req.BranchID); auditErr != nil {
			return auditErr
		}
		return uc.writeInviteEvent(txCtx, invite, plain)
	})
	if err != nil {
		_ = uc.inviteTokens.Delete(ctx, invite.ID)
		return nil, apperror.Wrap(err)
	}
	_ = branch
	view := accountInviteView(invite, uc.now())
	return &view, nil
}

// List returns invite rows. A Manager must scope to a branch they manage.
func (uc *AccountInviteUseCase) List(ctx context.Context, actor Actor, filter repositories.AccountInviteFilter, page repositories.AdminPageRequest) (*identitydto.AccountInvitePage, error) {
	if !actor.Has(roleslug.Admin) {
		if !actor.Has(roleslug.Manager) {
			return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
		}
		if filter.BranchID == nil {
			return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
		}
		grant, err := uc.roleGrants.GetActiveByAccountRoleBranch(ctx, actor.AccountID, roleslug.Manager, filter.BranchID)
		if err != nil && grant != nil {
			return nil, apperror.Wrap(err)
		}
		if grant == nil {
			return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
		}
	}

	result, err := uc.invites.List(ctx, filter, page)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	items := make([]identitydto.AccountInviteView, 0, len(result.Items))
	for _, invite := range result.Items {
		if invite == nil {
			continue
		}
		items = append(items, accountInviteView(invite, uc.now()))
	}
	return &identitydto.AccountInvitePage{Items: items, Page: page.Page, Limit: page.Limit, TotalItems: result.TotalItems}, nil
}

// Revoke moves a PENDING invite to REVOKED and drops its cached token.
func (uc *AccountInviteUseCase) Revoke(ctx context.Context, actor Actor, inviteID uuid.UUID) (*identitydto.AccountInviteView, error) {
	invite, err := uc.invites.GetByID(ctx, inviteID)
	if err != nil && invite != nil {
		return nil, apperror.Wrap(err)
	}
	if invite == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	if invite.Status != constants.InviteStatusPending {
		return nil, apperror.NewConflict(i18n.ErrorTitleConflict)
	}
	if err := uc.authorizeManage(ctx, actor, invite); err != nil {
		return nil, err
	}

	now := uc.now()
	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		revoked, revokeErr := uc.invites.Revoke(txCtx, invite.ID, now)
		if revokeErr != nil {
			return revokeErr
		}
		if !revoked {
			return apperror.NewConflict(i18n.ErrorTitleConflict)
		}
		return uc.audit.accountInviteRevoked(txCtx, actor.AccountID, invite.ID)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	_ = uc.inviteTokens.Delete(ctx, invite.ID)
	invite.Status = constants.InviteStatusRevoked
	view := accountInviteView(invite, now)
	return &view, nil
}

// Resend extends a PENDING, unexpired invite by 72 hours and re-emits the same
// cached token.
func (uc *AccountInviteUseCase) Resend(ctx context.Context, actor Actor, inviteID uuid.UUID) (*identitydto.AccountInviteView, error) {
	invite, err := uc.invites.GetByID(ctx, inviteID)
	if err != nil && invite != nil {
		return nil, apperror.Wrap(err)
	}
	if invite == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	now := uc.now()
	if invite.Status != constants.InviteStatusPending || invite.IsExpired(now) {
		return nil, identityerrors.NewInviteNotResendable()
	}
	if err := uc.authorizeManage(ctx, actor, invite); err != nil {
		return nil, err
	}

	key := "account_invite:" + invite.ID.String()
	inCooldown, err := uc.cooldowns.InCooldown(ctx, key)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if inCooldown {
		return nil, apperror.NewTooManyRequest(i18n.ErrorRateLimitExceeded)
	}
	token, err := uc.inviteTokens.Get(ctx, invite.ID)
	if err != nil {
		if errors.Is(err, ports.ErrInviteTokenNotFound) {
			return nil, identityerrors.NewInviteNotResendable()
		}
		return nil, apperror.Wrap(err)
	}

	expiresAt := now.Add(uc.inviteTTL)
	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		resent, resendErr := uc.invites.Resend(txCtx, invite.ID, now, expiresAt)
		if resendErr != nil {
			return resendErr
		}
		if !resent {
			return identityerrors.NewInviteNotResendable()
		}
		invite.ExpiresAt = expiresAt
		if auditErr := uc.audit.accountInviteResent(txCtx, actor.AccountID, invite.ID, expiresAt); auditErr != nil {
			return auditErr
		}
		return uc.writeInviteEvent(txCtx, invite, token)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if uc.resendCooldown > 0 {
		_ = uc.cooldowns.Start(ctx, key, uc.resendCooldown)
	}
	view := accountInviteView(invite, now)
	return &view, nil
}

// Accept consumes the token, validates the inviter/branch/grant rules and
// creates the account (anonymous) or grant (authenticated).
func (uc *AccountInviteUseCase) Accept(ctx context.Context, actorID uuid.UUID, req identitydto.AcceptAccountInviteRequest) (*identitydto.AccountInviteAcceptance, error) {
	plain := strings.TrimSpace(req.Token)
	if plain == "" {
		return nil, identityerrors.NewInviteInvalid()
	}
	invite, err := uc.invites.GetByTokenDigest(ctx, inviteTokenDigest(plain))
	if err != nil && invite != nil {
		return nil, apperror.Wrap(err)
	}
	if invite == nil {
		return nil, identityerrors.NewInviteInvalid()
	}
	now := uc.now()
	if invite.Status != constants.InviteStatusPending || invite.IsExpired(now) {
		return nil, identityerrors.NewInviteInvalid()
	}
	if _, err := uc.activeBranch(ctx, invite.BranchID); err != nil {
		return nil, err
	}
	if err := uc.inviterAuthorized(ctx, invite); err != nil {
		return nil, err
	}

	var account *entities.Account
	accountCreated := false
	if actorID != uuid.Nil {
		account, err = uc.accounts.GetByID(ctx, actorID)
		if err != nil && account != nil {
			return nil, apperror.Wrap(err)
		}
		if account == nil {
			return nil, apperror.NewUnauthorized(i18n.ErrorAuthRequired)
		}
		if !strings.EqualFold(account.Email, invite.Email) {
			return nil, identityerrors.NewInviteEmailMismatch()
		}
		if !account.IsActive() {
			return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
		}
	} else {
		account, err = uc.createInvitedAccount(ctx, invite, req)
		if err != nil {
			return nil, err
		}
		accountCreated = true
	}

	exists, err := uc.roleGrants.ExistsActive(ctx, account.ID, invite.RoleSlug, &invite.BranchID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if exists {
		return nil, identityerrors.NewGrantConflict()
	}
	grant, err := entities.NewRoleGrant(account.ID, invite.RoleSlug, &invite.BranchID, &invite.InvitedBy, nil)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if accountCreated {
			if createErr := uc.accounts.Create(txCtx, account); createErr != nil {
				return createErr
			}
		} else {
			if _, bumpErr := uc.accounts.IncrementTokenVersion(txCtx, account.ID); bumpErr != nil {
				return bumpErr
			}
		}
		if createErr := uc.roleGrants.Create(txCtx, grant); createErr != nil {
			return createErr
		}
		accepted, acceptErr := uc.invites.Accept(txCtx, invite.ID, account.ID, now)
		if acceptErr != nil {
			return acceptErr
		}
		if !accepted {
			return identityerrors.NewInviteInvalid()
		}
		if err := uc.audit.accountInviteAccepted(txCtx, account.ID, invite.ID, account.ID); err != nil {
			return err
		}
		return uc.invalidateAuthState(txCtx, account.ID)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	_ = uc.inviteTokens.Delete(ctx, invite.ID)
	return &identitydto.AccountInviteAcceptance{
		InviteID:       invite.ID,
		AccountID:      account.ID,
		AccountCreated: accountCreated,
		Role:           invite.RoleSlug,
		BranchID:       invite.BranchID,
	}, nil
}

func (uc *AccountInviteUseCase) invalidateAuthState(ctx context.Context, accountID uuid.UUID) error {
	if uc.invalidator == nil {
		return nil
	}
	return uc.invalidator.Invalidate(ctx, accountID)
}

func (uc *AccountInviteUseCase) createInvitedAccount(ctx context.Context, invite *entities.AccountInvite, req identitydto.AcceptAccountInviteRequest) (*entities.Account, error) {
	displayName, password, phone := "", "", ""
	if req.DisplayName != nil {
		displayName = *req.DisplayName
	}
	if req.Password != nil {
		password = *req.Password
	}
	if req.Phone != nil {
		phone = *req.Phone
	}
	if err := validateInviteIdentity(displayName, password, phone); err != nil {
		return nil, err
	}
	existing, err := uc.accounts.GetByEmail(ctx, invite.Email)
	if err != nil && existing != nil {
		return nil, apperror.Wrap(err)
	}
	if existing != nil {
		return nil, apperror.NewConflict(i18n.ErrorTitleConflict)
	}
	passwordHash, err := uc.passwords.Hash(password)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	phone = strings.TrimSpace(phone)
	account, err := entities.NewAccount(invite.Email, strings.TrimSpace(displayName), &passwordHash, &phone)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	return account, nil
}

func (uc *AccountInviteUseCase) activeBranch(ctx context.Context, branchID uuid.UUID) (*entities.Branch, error) {
	branch, err := uc.branches.GetByID(ctx, branchID)
	if err != nil && branch != nil {
		return nil, apperror.Wrap(err)
	}
	if branch == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	if !branch.IsActive() {
		return nil, identityerrors.NewBranchDisabled()
	}
	return branch, nil
}

func (uc *AccountInviteUseCase) authorizeCreate(ctx context.Context, actor Actor, role roleslug.RoleSlug, branchID uuid.UUID) error {
	if actor.Has(roleslug.Admin) {
		return nil
	}
	if !actor.Has(roleslug.Manager) || role != roleslug.Staff {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	grant, err := uc.roleGrants.GetActiveByAccountRoleBranch(ctx, actor.AccountID, roleslug.Manager, &branchID)
	if err != nil && grant != nil {
		return apperror.Wrap(err)
	}
	if grant == nil {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	return nil
}

func (uc *AccountInviteUseCase) authorizeManage(ctx context.Context, actor Actor, invite *entities.AccountInvite) error {
	if actor.Has(roleslug.Admin) {
		return nil
	}
	if !actor.Has(roleslug.Manager) || invite.RoleSlug != roleslug.Staff {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	grant, err := uc.roleGrants.GetActiveByAccountRoleBranch(ctx, actor.AccountID, roleslug.Manager, &invite.BranchID)
	if err != nil && grant != nil {
		return apperror.Wrap(err)
	}
	if grant == nil {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	return nil
}

func (uc *AccountInviteUseCase) inviterAuthorized(ctx context.Context, invite *entities.AccountInvite) error {
	if invite.RoleSlug == roleslug.Manager {
		grant, err := uc.roleGrants.GetActiveByAccountRoleBranch(ctx, invite.InvitedBy, roleslug.Admin, nil)
		if err != nil && grant != nil {
			return apperror.Wrap(err)
		}
		if grant == nil {
			return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
		}
		return nil
	}
	adminGrant, err := uc.roleGrants.GetActiveByAccountRoleBranch(ctx, invite.InvitedBy, roleslug.Admin, nil)
	if err != nil && adminGrant != nil {
		return apperror.Wrap(err)
	}
	if adminGrant != nil {
		return nil
	}
	managerGrant, err := uc.roleGrants.GetActiveByAccountRoleBranch(ctx, invite.InvitedBy, roleslug.Manager, &invite.BranchID)
	if err != nil && managerGrant != nil {
		return apperror.Wrap(err)
	}
	if managerGrant == nil {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	return nil
}

func (uc *AccountInviteUseCase) writeInviteEvent(ctx context.Context, invite *entities.AccountInvite, token string) error {
	occurredAt := uc.now()
	messageID, err := id.New()
	if err != nil {
		return err
	}
	envelope := identityEventEnvelope{
		MessageID:    messageID.String(),
		EventType:    eventTypeAccountInviteCreated,
		EventVersion: identityEventVersion,
		OccurredAt:   occurredAt,
		Producer:     uc.producer,
		Locale:       string(i18n.FromContext(ctx)),
		Payload: accountInvitePayload{
			InviteID:  invite.ID,
			Token:     token,
			ExpiresAt: invite.ExpiresAt,
			Role:      string(invite.RoleSlug),
			BranchID:  invite.BranchID,
			InvitedBy: invite.InvitedBy,
		},
	}
	raw, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	recordID, err := id.New()
	if err != nil {
		return err
	}
	record := &sharedrepos.OutboxRecord{
		ID:        recordID,
		Topic:     eventTypeAccountInviteCreated,
		Payload:   sharedrepos.JSONField(raw),
		Headers:   sharedrepos.JSONField([]byte("{}")),
		Status:    sharedrepos.OutboxStatusPending,
		CreatedAt: occurredAt,
		UpdatedAt: occurredAt,
	}
	return uc.outbox.Create(ctx, record)
}

func accountInviteView(invite *entities.AccountInvite, now time.Time) identitydto.AccountInviteView {
	status := invite.Status
	if status == constants.InviteStatusPending && !invite.ExpiresAt.After(now) {
		status = constants.InviteStatusExpired
	}
	return identitydto.AccountInviteView{
		ID:         invite.ID,
		Email:      invite.Email,
		Role:       invite.RoleSlug,
		BranchID:   invite.BranchID,
		InvitedBy:  invite.InvitedBy,
		Status:     status,
		ExpiresAt:  invite.ExpiresAt,
		AcceptedAt: invite.AcceptedAt,
		CreatedAt:  invite.CreatedAt,
	}
}

func inviteTokenDigest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func validateInviteIdentity(displayName, password, phone string) error {
	displayName = strings.TrimSpace(displayName)
	if length := utf8.RuneCountInString(displayName); length < 2 || length > 100 {
		return apperror.NewBadRequest(i18n.ValidationMin, i18n.FieldLabelKey("displayName"), "2")
	}
	if err := validateNewPassword(password); err != nil {
		return err
	}
	if !invitePhonePattern.MatchString(strings.TrimSpace(phone)) {
		return apperror.NewBadRequest(i18n.ValidationDefault, i18n.FieldLabelKey("phone"), "invalid")
	}
	return nil
}
