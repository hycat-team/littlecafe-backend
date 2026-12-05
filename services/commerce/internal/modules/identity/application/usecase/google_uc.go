package usecase

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	identityerrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/mapper"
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

const (
	eventTypeGoogleUnlinkOTPRequested = "identity.google_unlink_otp.requested"
	googleProviderName                = "google"
)

// GoogleUseCaseDeps groups the Google exchange, link and unlink dependencies.
type GoogleUseCaseDeps struct {
	UnitOfWork      sharedrepos.IUnitOfWork
	Accounts        repositories.AccountRepository
	Identities      repositories.AccountIdentityRepository
	RoleGrants      repositories.RoleGrantRepository
	RefreshSessions repositories.RefreshSessionRepository
	Registrations   ports.RegistrationStore
	OTP             ports.OTPStore
	OTPGenerator    ports.OTPGenerator
	Tokens          ports.TokenService
	OAuth           ports.OAuthProvider
	Outbox          sharedrepos.OutboxRepository
	Audit           appaudit.Recorder
	RedirectURIs    []string
	OTPPolicy       ports.OTPPolicy
	Producer        string
	Now             func() time.Time
}

// GoogleUseCase owns the BFF code-exchange flow, password-authenticated link
// flow and the OTP-protected unlink flow. It never logs or persists Google
// credentials or OTP values.
type GoogleUseCase struct {
	uow             sharedrepos.IUnitOfWork
	accounts        repositories.AccountRepository
	identities      repositories.AccountIdentityRepository
	roleGrants      repositories.RoleGrantRepository
	refreshSessions repositories.RefreshSessionRepository
	registrations   ports.RegistrationStore
	otpStore        ports.OTPStore
	otpGenerator    ports.OTPGenerator
	tokens          ports.TokenService
	oauth           ports.OAuthProvider
	outbox          sharedrepos.OutboxRepository
	audit           *auditHelper
	redirectURIs    []string
	policy          ports.OTPPolicy
	producer        string
	now             func() time.Time
}

// NewGoogleUseCase validates the dependency set.
func NewGoogleUseCase(deps GoogleUseCaseDeps) (*GoogleUseCase, error) {
	switch {
	case deps.UnitOfWork == nil:
		return nil, errors.New("identity: google use case requires a unit of work")
	case deps.Accounts == nil:
		return nil, errors.New("identity: google use case requires an account repository")
	case deps.Identities == nil:
		return nil, errors.New("identity: google use case requires an account identity repository")
	case deps.RoleGrants == nil:
		return nil, errors.New("identity: google use case requires a role grant repository")
	case deps.RefreshSessions == nil:
		return nil, errors.New("identity: google use case requires a refresh session repository")
	case deps.Registrations == nil:
		return nil, errors.New("identity: google use case requires a registration store")
	case deps.OTP == nil:
		return nil, errors.New("identity: google use case requires an otp store")
	case deps.OTPGenerator == nil:
		return nil, errors.New("identity: google use case requires an otp generator")
	case deps.Tokens == nil:
		return nil, errors.New("identity: google use case requires a token service")
	case deps.OAuth == nil:
		return nil, errors.New("identity: google use case requires an oauth provider")
	case deps.Outbox == nil:
		return nil, errors.New("identity: google use case requires an outbox repository")
	case deps.Audit == nil:
		return nil, errors.New("identity: google use case requires an audit recorder")
	}

	producer := strings.TrimSpace(deps.Producer)
	if producer == "" {
		producer = defaultEventProducer
	}
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	redirects := make([]string, 0, len(deps.RedirectURIs))
	for _, uri := range deps.RedirectURIs {
		if trimmed := strings.TrimSpace(uri); trimmed != "" {
			redirects = append(redirects, trimmed)
		}
	}

	return &GoogleUseCase{
		uow:             deps.UnitOfWork,
		accounts:        deps.Accounts,
		identities:      deps.Identities,
		roleGrants:      deps.RoleGrants,
		refreshSessions: deps.RefreshSessions,
		registrations:   deps.Registrations,
		otpStore:        deps.OTP,
		otpGenerator:    deps.OTPGenerator,
		tokens:          deps.Tokens,
		oauth:           deps.OAuth,
		outbox:          deps.Outbox,
		audit:           newAuditHelper(deps.Audit),
		redirectURIs:    redirects,
		policy:          normalizeOTPPolicy(deps.OTPPolicy),
		producer:        producer,
		now:             now,
	}, nil
}

// Exchange logs in or creates a Guardian from a verified Google identity.
func (uc *GoogleUseCase) Exchange(ctx context.Context, req identitydto.GoogleExchangeRequest) (*identitydto.TokenResponse, error) {
	identity, err := uc.exchangeIdentity(ctx, req)
	if err != nil {
		return nil, err
	}

	// A provider identity already linked to an account wins even when the
	// verified email changed at Google. The link, not the email, is identity.
	if linked, lookupErr := uc.identities.GetByProviderUserID(ctx, constants.IdentityProviderGoogle, identity.ProviderUserID); lookupErr == nil && linked != nil {
		account, accountErr := uc.accounts.GetByID(ctx, linked.AccountID)
		if accountErr != nil && account != nil {
			return nil, apperror.Wrap(accountErr)
		}
		if account == nil {
			return nil, newInvalidCredentials()
		}
		return uc.loginAccount(ctx, account)
	}

	account, lookupErr := uc.accounts.GetByEmail(ctx, identity.Email)
	if lookupErr != nil && account != nil {
		return nil, apperror.Wrap(lookupErr)
	}
	if account != nil {
		if account.PasswordHash != nil {
			return nil, identityerrors.NewGoogleConflict()
		}
		if !account.IsActive() {
			return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
		}
		if err := uc.attachGoogleIdentity(ctx, account.ID, identity.ProviderUserID); err != nil {
			return nil, err
		}
		return uc.loginAccount(ctx, account)
	}

	// A pending password registration for the same email is cancelled: the
	// Google email is already verified, so keeping the unverified password
	// payload would only block the account.
	if pending, pendingErr := uc.registrations.GetByEmail(ctx, identity.Email); pendingErr == nil && pending != nil {
		_ = uc.otpStore.Clear(ctx, ports.OTPPurposeRegistration, pending.RegistrationID)
		_ = uc.registrations.Delete(ctx, pending.RegistrationID)
	} else if pendingErr != nil && !errors.Is(pendingErr, ports.ErrRegistrationNotFound) {
		return nil, apperror.Wrap(pendingErr)
	}

	return uc.createGoogleAccount(ctx, identity)
}

// Link attaches Google to an already password-authenticated account.
func (uc *GoogleUseCase) Link(ctx context.Context, accountID uuid.UUID, req identitydto.GoogleExchangeRequest) (*identitydto.AccountProfile, error) {
	account, err := uc.accounts.GetByID(ctx, accountID)
	if err != nil && account != nil {
		return nil, apperror.Wrap(err)
	}
	if account == nil {
		return nil, newInvalidCredentials()
	}
	if account.PasswordHash == nil {
		return nil, identityerrors.NewGoogleConflict()
	}
	if !account.IsActive() {
		return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}

	identity, err := uc.exchangeIdentity(ctx, req)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(identity.Email, account.Email) {
		return nil, identityerrors.NewGoogleConflict()
	}

	if linked, lookupErr := uc.identities.GetByProviderUserID(ctx, constants.IdentityProviderGoogle, identity.ProviderUserID); lookupErr == nil && linked != nil {
		return nil, identityerrors.NewGoogleConflict()
	}
	existing, err := uc.identities.GetByAccountAndProvider(ctx, account.ID, constants.IdentityProviderGoogle)
	if err != nil && existing != nil {
		return nil, apperror.Wrap(err)
	}
	if existing != nil {
		return nil, identityerrors.NewGoogleConflict()
	}

	link, err := entities.NewAccountIdentity(account.ID, constants.IdentityProviderGoogle, identity.ProviderUserID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if createErr := uc.identities.Create(txCtx, link); createErr != nil {
			return createErr
		}
		return uc.audit.googleLinked(txCtx, account.ID)
	}); err != nil {
		return nil, apperror.Wrap(err)
	}

	grants, err := uc.roleGrants.ListActiveByAccount(ctx, account.ID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	profile := mapper.AccountProfileFromAccount(account, activeRoleGrants(grants), nil)
	return &profile, nil
}

// RequestUnlink issues a one-time OTP for removing the Google link. The account
// must still have a local password so unlink cannot lock the user out.
func (uc *GoogleUseCase) RequestUnlink(ctx context.Context, accountID uuid.UUID) error {
	account, err := uc.accounts.GetByID(ctx, accountID)
	if err != nil && account != nil {
		return apperror.Wrap(err)
	}
	if account == nil {
		return newInvalidCredentials()
	}
	if account.PasswordHash == nil {
		return identityerrors.NewGoogleUnlinkRequiresPassword()
	}
	link, err := uc.identities.GetByAccountAndProvider(ctx, accountID, constants.IdentityProviderGoogle)
	if err != nil && link != nil {
		return apperror.Wrap(err)
	}
	if link == nil {
		return identityerrors.NewGoogleConflict()
	}

	cooldown, err := uc.otpStore.InCooldown(ctx, ports.OTPPurposeGoogleUnlink, accountID)
	if err != nil {
		return apperror.Wrap(err)
	}
	if cooldown {
		return apperror.NewTooManyRequest(i18n.ErrorRateLimitExceeded)
	}
	code, err := uc.otpGenerator.Generate(uc.policy.Length)
	if err != nil {
		return apperror.Wrap(err)
	}
	if err := uc.otpStore.Issue(ctx, ports.OTPPurposeGoogleUnlink, accountID, code); err != nil {
		return apperror.Wrap(err)
	}
	return uc.writeUnlinkOTPEvent(ctx, accountID, code)
}

// ConfirmUnlink verifies the OTP and removes the Google identity.
func (uc *GoogleUseCase) ConfirmUnlink(ctx context.Context, accountID uuid.UUID, req identitydto.GoogleUnlinkConfirmRequest) error {
	account, err := uc.accounts.GetByID(ctx, accountID)
	if err != nil && account != nil {
		return apperror.Wrap(err)
	}
	if account == nil {
		return newInvalidCredentials()
	}
	code := strings.TrimSpace(req.OTPCode)
	if !isOTPCode(code, uc.policy.Length) {
		return identityerrors.NewOTPInvalid()
	}
	stored, err := uc.otpStore.GetCode(ctx, ports.OTPPurposeGoogleUnlink, accountID)
	if err != nil {
		return identityerrors.NewOTPInvalid()
	}
	if subtle.ConstantTimeCompare([]byte(stored), []byte(code)) != 1 {
		attempts, recordErr := uc.otpStore.RecordFailure(ctx, ports.OTPPurposeGoogleUnlink, accountID)
		if recordErr != nil {
			return apperror.Wrap(recordErr)
		}
		if attempts >= uc.policy.MaxAttempts {
			_ = uc.otpStore.Clear(ctx, ports.OTPPurposeGoogleUnlink, accountID)
		}
		return identityerrors.NewOTPInvalid()
	}
	if err := uc.otpStore.Clear(ctx, ports.OTPPurposeGoogleUnlink, accountID); err != nil {
		return apperror.Wrap(err)
	}

	deleted, err := uc.identities.DeleteByAccountAndProvider(ctx, accountID, constants.IdentityProviderGoogle)
	if err != nil {
		return apperror.Wrap(err)
	}
	if deleted == 0 {
		return nil
	}
	if err := uc.audit.googleUnlinkConfirmed(ctx, accountID); err != nil {
		return apperror.Wrap(err)
	}
	return nil
}

func (uc *GoogleUseCase) exchangeIdentity(ctx context.Context, req identitydto.GoogleExchangeRequest) (ports.OAuthIdentity, error) {
	if err := uc.validateRedirect(req.RedirectURI); err != nil {
		return ports.OAuthIdentity{}, err
	}
	if strings.TrimSpace(req.Code) == "" {
		return ports.OAuthIdentity{}, apperror.NewBadRequest(i18n.ValidationRequired, "code")
	}
	codeVerifier := strings.TrimSpace(req.CodeVerifier)
	if codeVerifier == "" {
		return ports.OAuthIdentity{}, apperror.NewBadRequest(i18n.ValidationRequired, "codeVerifier")
	}
	if len(codeVerifier) < 43 || len(codeVerifier) > 128 {
		return ports.OAuthIdentity{}, apperror.NewBadRequest(i18n.ValidationParamInvalid, "codeVerifier")
	}
	identity, err := uc.oauth.Exchange(ctx, req.Code, req.RedirectURI, codeVerifier)
	if err != nil {
		return ports.OAuthIdentity{}, apperror.NewUpstreamUnavailable(err)
	}
	identity.Email = normalizeEmail(identity.Email)
	identity.ProviderUserID = strings.TrimSpace(identity.ProviderUserID)
	if identity.Email == "" || identity.ProviderUserID == "" {
		return ports.OAuthIdentity{}, apperror.NewBadRequest(i18n.ValidationParamInvalid, "code")
	}
	return identity, nil
}

func (uc *GoogleUseCase) validateRedirect(uri string) error {
	trimmed := strings.TrimSpace(uri)
	for _, allowed := range uc.redirectURIs {
		if trimmed == allowed {
			return nil
		}
	}
	return apperror.NewBadRequest(i18n.ValidationParamInvalid, i18n.FieldLabelKey("redirectUri"))
}

func (uc *GoogleUseCase) attachGoogleIdentity(ctx context.Context, accountID uuid.UUID, providerUserID string) error {
	link, err := entities.NewAccountIdentity(accountID, constants.IdentityProviderGoogle, providerUserID)
	if err != nil {
		return apperror.Wrap(err)
	}
	if err := uc.identities.Create(ctx, link); err != nil {
		return apperror.Wrap(err)
	}
	return nil
}

func (uc *GoogleUseCase) createGoogleAccount(ctx context.Context, identity ports.OAuthIdentity) (*identitydto.TokenResponse, error) {
	account, err := entities.NewAccount(identity.Email, googleDisplayName(identity.Name, identity.Email), nil, nil)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	grant, err := entities.NewRoleGrant(account.ID, roleslug.Guardian, nil, nil, nil)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	link, err := entities.NewAccountIdentity(account.ID, constants.IdentityProviderGoogle, identity.ProviderUserID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	refreshToken, err := uc.tokens.NewRefreshToken()
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	familyID, err := id.New()
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	session, err := entities.NewRefreshSession(account.ID, familyID, refreshToken.Digest, refreshToken.ExpiresAt)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	accessToken, err := uc.tokens.SignAccessToken(ports.AccessTokenInput{
		AccountID:    account.ID,
		Email:        account.Email,
		Roles:        mapper.RoleClaimsFromGrants([]*entities.RoleGrant{grant}),
		TokenVersion: account.TokenVersion,
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	if err := uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if createErr := uc.accounts.Create(txCtx, account); createErr != nil {
			return createErr
		}
		if createErr := uc.roleGrants.Create(txCtx, grant); createErr != nil {
			return createErr
		}
		if createErr := uc.identities.Create(txCtx, link); createErr != nil {
			return createErr
		}
		if createErr := uc.refreshSessions.Create(txCtx, session); createErr != nil {
			return createErr
		}
		return uc.audit.loginWithMethod(txCtx, account.ID, googleProviderName)
	}); err != nil {
		return nil, apperror.Wrap(err)
	}

	response := mapper.TokenResponseFromIssue(account, []*entities.RoleGrant{grant}, accessToken, refreshToken)
	return &response, nil
}

func (uc *GoogleUseCase) loginAccount(ctx context.Context, account *entities.Account) (*identitydto.TokenResponse, error) {
	if !account.IsActive() {
		return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	grants, err := uc.roleGrants.ListActiveByAccount(ctx, account.ID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	grants = activeRoleGrants(grants)
	if len(grants) == 0 {
		return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	refreshToken, err := uc.tokens.NewRefreshToken()
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	familyID, err := id.New()
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	session, err := entities.NewRefreshSession(account.ID, familyID, refreshToken.Digest, refreshToken.ExpiresAt)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	accessToken, err := uc.tokens.SignAccessToken(ports.AccessTokenInput{
		AccountID:    account.ID,
		Email:        account.Email,
		Roles:        mapper.RoleClaimsFromGrants(grants),
		TokenVersion: account.TokenVersion,
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if createErr := uc.refreshSessions.Create(txCtx, session); createErr != nil {
			return createErr
		}
		return uc.audit.loginWithMethod(txCtx, account.ID, googleProviderName)
	}); err != nil {
		return nil, apperror.Wrap(err)
	}
	response := mapper.TokenResponseFromIssue(account, grants, accessToken, refreshToken)
	return &response, nil
}

func (uc *GoogleUseCase) writeUnlinkOTPEvent(ctx context.Context, accountID uuid.UUID, code string) error {
	occurredAt := uc.now()
	messageID, err := id.New()
	if err != nil {
		return apperror.Wrap(err)
	}
	envelope := identityEventEnvelope{
		MessageID:    messageID.String(),
		EventType:    eventTypeGoogleUnlinkOTPRequested,
		EventVersion: identityEventVersion,
		OccurredAt:   occurredAt,
		Producer:     uc.producer,
		Locale:       string(i18n.FromContext(ctx)),
		Payload: googleUnlinkOTPPayload{
			AccountID: accountID,
			OTP:       code,
			ExpiresAt: occurredAt.Add(uc.policy.TTL),
		},
	}
	raw, err := json.Marshal(envelope)
	if err != nil {
		return apperror.Wrap(err)
	}
	recordID, err := id.New()
	if err != nil {
		return apperror.Wrap(err)
	}
	record := &sharedrepos.OutboxRecord{
		ID:        recordID,
		Topic:     eventTypeGoogleUnlinkOTPRequested,
		Payload:   sharedrepos.JSONField(raw),
		Headers:   sharedrepos.JSONField([]byte("{}")),
		Status:    sharedrepos.OutboxStatusPending,
		CreatedAt: occurredAt,
		UpdatedAt: occurredAt,
	}
	if err := uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if auditErr := uc.audit.googleUnlinkRequested(txCtx, accountID); auditErr != nil {
			return auditErr
		}
		return uc.outbox.Create(txCtx, record)
	}); err != nil {
		return apperror.Wrap(err)
	}
	return nil
}

type googleUnlinkOTPPayload struct {
	AccountID uuid.UUID `json:"accountId"`
	OTP       string    `json:"otp"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func googleDisplayName(name, email string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		if at := strings.Index(email, "@"); at > 0 {
			name = email[:at]
		}
	}
	name = strings.TrimSpace(name)
	if len([]rune(name)) < 2 {
		name = "Guardian"
	}
	if len([]rune(name)) > 100 {
		name = string([]rune(name)[:100])
	}
	return name
}
