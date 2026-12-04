package usecase

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	identityerrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/mapper"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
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
	defaultOTPLength         = 6
	defaultOTPTTL            = 15 * time.Minute
	defaultOTPResendCooldown = time.Minute
	defaultOTPMaxAttempts    = 5

	identityEventVersion              = 1
	eventTypeRegistrationOTPRequested = "identity.registration_otp.requested"
	defaultEventProducer              = "commerce"
)

// RegisterUseCaseDeps is the explicit dependency set of the registration flow.
// Policy comes from configs/commerce.yaml identity.otp and defaults to the
// documented 6 digits / 15 minutes / 60 seconds / 5 attempts when zero.
type RegisterUseCaseDeps struct {
	UnitOfWork      sharedrepos.IUnitOfWork
	Accounts        repositories.AccountRepository
	RoleGrants      repositories.RoleGrantRepository
	RefreshSessions repositories.RefreshSessionRepository
	Registrations   ports.RegistrationStore
	OTP             ports.OTPStore
	Outbox          sharedrepos.OutboxRepository
	Passwords       ports.PasswordHasher
	OTPGenerator    ports.OTPGenerator
	Tokens          ports.TokenService
	Audit           appaudit.Recorder
	Policy          ports.OTPPolicy
	Producer        string
	Now             func() time.Time
}

// RegisterUseCase implements Guardian self-registration, OTP confirmation with
// auto-login, OTP resend and the pending-registration status resource. An
// account row is created only when a valid OTP is confirmed.
type RegisterUseCase struct {
	uow             sharedrepos.IUnitOfWork
	accounts        repositories.AccountRepository
	roleGrants      repositories.RoleGrantRepository
	refreshSessions repositories.RefreshSessionRepository
	registrations   ports.RegistrationStore
	otpStore        ports.OTPStore
	outbox          sharedrepos.OutboxRepository
	passwords       ports.PasswordHasher
	otpGenerator    ports.OTPGenerator
	tokens          ports.TokenService
	audit           *auditHelper
	policy          ports.OTPPolicy
	producer        string
	now             func() time.Time
}

// NewRegisterUseCase validates the dependencies and applies OTP defaults.
func NewRegisterUseCase(deps RegisterUseCaseDeps) (*RegisterUseCase, error) {
	switch {
	case deps.UnitOfWork == nil:
		return nil, errors.New("identity: register use case requires a unit of work")
	case deps.Accounts == nil:
		return nil, errors.New("identity: register use case requires an account repository")
	case deps.RoleGrants == nil:
		return nil, errors.New("identity: register use case requires a role grant repository")
	case deps.RefreshSessions == nil:
		return nil, errors.New("identity: register use case requires a refresh session repository")
	case deps.Registrations == nil:
		return nil, errors.New("identity: register use case requires a registration store")
	case deps.OTP == nil:
		return nil, errors.New("identity: register use case requires an otp store")
	case deps.Outbox == nil:
		return nil, errors.New("identity: register use case requires an outbox repository")
	case deps.Passwords == nil:
		return nil, errors.New("identity: register use case requires a password hasher")
	case deps.OTPGenerator == nil:
		return nil, errors.New("identity: register use case requires an otp generator")
	case deps.Tokens == nil:
		return nil, errors.New("identity: register use case requires a token service")
	case deps.Audit == nil:
		return nil, errors.New("identity: register use case requires an audit recorder")
	}

	producer := strings.TrimSpace(deps.Producer)
	if producer == "" {
		producer = defaultEventProducer
	}
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}

	return &RegisterUseCase{
		uow:             deps.UnitOfWork,
		accounts:        deps.Accounts,
		roleGrants:      deps.RoleGrants,
		refreshSessions: deps.RefreshSessions,
		registrations:   deps.Registrations,
		otpStore:        deps.OTP,
		outbox:          deps.Outbox,
		passwords:       deps.Passwords,
		otpGenerator:    deps.OTPGenerator,
		tokens:          deps.Tokens,
		audit:           newAuditHelper(deps.Audit),
		policy:          normalizeOTPPolicy(deps.Policy),
		producer:        producer,
		now:             now,
	}, nil
}

// Register stores the pending Guardian registration and emails an OTP. It
// never creates an account; a re-register of the same pending email overwrites
// the payload after the 60 second OTP cooldown and keeps the existing
// registration id.
func (uc *RegisterUseCase) Register(ctx context.Context, req identitydto.RegisterRequest) (*identitydto.RegisterAccepted, error) {
	email := normalizeEmail(req.Email)
	if err := validateRegisterRequest(req, email); err != nil {
		return nil, err
	}

	account, err := uc.accounts.GetByEmail(ctx, email)
	if err != nil && account != nil {
		return nil, apperror.Wrap(err)
	}
	if account != nil {
		return nil, identityerrors.NewEmailAlreadyRegistered()
	}

	now := uc.now()
	registrationID, err := id.New()
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	existing, err := uc.registrations.GetByEmail(ctx, email)
	switch {
	case err == nil && existing != nil:
		inCooldown, cooldownErr := uc.otpStore.InCooldown(ctx, ports.OTPPurposeRegistration, existing.RegistrationID)
		if cooldownErr != nil {
			return nil, apperror.Wrap(cooldownErr)
		}
		if inCooldown {
			return nil, apperror.NewTooManyRequest(i18n.ErrorRateLimitExceeded)
		}
		registrationID = existing.RegistrationID
	case err != nil && !errors.Is(err, ports.ErrRegistrationNotFound):
		return nil, apperror.Wrap(err)
	}

	passwordHash, err := uc.passwords.Hash(req.Password)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	code, err := uc.otpGenerator.Generate(uc.policy.Length)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	data := ports.RegistrationData{
		RegistrationID:    registrationID,
		Email:             email,
		PasswordHash:      passwordHash,
		DisplayName:       strings.TrimSpace(req.DisplayName),
		Phone:             strings.TrimSpace(req.Phone),
		CreatedAt:         now,
		OTPExpiresAt:      now.Add(uc.policy.TTL),
		ResendAvailableAt: now.Add(uc.policy.ResendCooldown),
	}
	if err := uc.registrations.Save(ctx, data); err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := uc.otpStore.Issue(ctx, ports.OTPPurposeRegistration, registrationID, code); err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := uc.writeRegistrationOTPEvent(ctx, data, code, false); err != nil {
		uc.clearRegistration(ctx, registrationID)
		return nil, apperror.Wrap(err)
	}

	accepted := mapper.RegisterAcceptedFromRegistration(data, now)
	return &accepted, nil
}

// ConfirmOTP verifies the OTP, creates the ACTIVE Guardian account with its
// GUARDIAN grant and refresh session in one transaction, records audit and
// returns an auto-login token pair.
func (uc *RegisterUseCase) ConfirmOTP(ctx context.Context, req identitydto.ConfirmRegistrationOTPRequest) (*identitydto.TokenResponse, error) {
	code := strings.TrimSpace(req.OTPCode)
	if code == "" {
		return nil, apperror.NewBadRequest(i18n.ValidationRequired, i18n.FieldLabelKey("otp"))
	}
	if !isOTPCode(code, uc.policy.Length) {
		return nil, apperror.NewBadRequest(i18n.ValidationLen, i18n.FieldLabelKey("otp"), strconv.Itoa(uc.policy.Length))
	}
	if !hasRegistrationIdentifier(req.RegistrationID, req.Email) {
		return nil, apperror.NewBadRequest(i18n.ValidationRequired, "registrationId")
	}

	data, err := uc.findRegistration(ctx, req.RegistrationID, req.Email)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, newRegistrationExpired()
	}

	now := uc.now()
	if !now.Before(data.OTPExpiresAt) {
		return nil, newRegistrationExpired()
	}

	storedCode, err := uc.otpStore.GetCode(ctx, ports.OTPPurposeRegistration, data.RegistrationID)
	if err != nil {
		if errors.Is(err, ports.ErrOTPNotFound) {
			return nil, newRegistrationExpired()
		}
		return nil, apperror.Wrap(err)
	}
	if subtle.ConstantTimeCompare([]byte(storedCode), []byte(code)) != 1 {
		if _, failureErr := uc.otpStore.RecordFailure(ctx, ports.OTPPurposeRegistration, data.RegistrationID); failureErr != nil {
			return nil, apperror.Wrap(failureErr)
		}
		return nil, identityerrors.NewOTPInvalid()
	}

	// Re-check after OTP verification: a concurrent registration or a Google
	// login may have created the account since the pending data was written.
	existing, err := uc.accounts.GetByEmail(ctx, data.Email)
	if err != nil && existing != nil {
		return nil, apperror.Wrap(err)
	}
	if existing != nil {
		uc.clearRegistration(ctx, data.RegistrationID)
		return nil, identityerrors.NewEmailAlreadyRegistered()
	}

	passwordHash := data.PasswordHash
	phone := data.Phone
	account, err := entities.NewAccount(data.Email, data.DisplayName, &passwordHash, &phone)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	grant, err := entities.NewRoleGrant(account.ID, roleslug.Guardian, nil, nil, nil)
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

	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if createErr := uc.accounts.Create(txCtx, account); createErr != nil {
			return createErr
		}
		if createErr := uc.roleGrants.Create(txCtx, grant); createErr != nil {
			return createErr
		}
		if createErr := uc.refreshSessions.Create(txCtx, session); createErr != nil {
			return createErr
		}
		return uc.audit.registrationConfirmed(txCtx, data.RegistrationID, account.ID)
	})
	if err != nil {
		// A unique-email race surfaces here; the transaction already rolled
		// back the grant/session/audit rows.
		if raced, lookupErr := uc.accounts.GetByEmail(ctx, data.Email); lookupErr == nil && raced != nil {
			uc.clearRegistration(ctx, data.RegistrationID)
			return nil, identityerrors.NewEmailAlreadyRegistered()
		}
		return nil, apperror.Wrap(err)
	}

	uc.clearRegistration(ctx, data.RegistrationID)
	response := mapper.TokenResponseFromIssue(account, []*entities.RoleGrant{grant}, accessToken, refreshToken)
	return &response, nil
}

// ResendOTP issues a fresh registration OTP after the 60 second cooldown. The
// pending payload and registration id are preserved; a stale id falls back to
// the email index.
func (uc *RegisterUseCase) ResendOTP(ctx context.Context, req identitydto.ResendRegistrationOTPRequest) (*identitydto.RegisterAccepted, error) {
	if !hasRegistrationIdentifier(req.RegistrationID, req.Email) {
		return nil, apperror.NewBadRequest(i18n.ValidationRequired, "registrationId")
	}

	data, err := uc.findRegistration(ctx, req.RegistrationID, req.Email)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, newRegistrationNotFound()
	}

	inCooldown, err := uc.otpStore.InCooldown(ctx, ports.OTPPurposeRegistration, data.RegistrationID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if inCooldown {
		return nil, apperror.NewTooManyRequest(i18n.ErrorRateLimitExceeded)
	}

	code, err := uc.otpGenerator.Generate(uc.policy.Length)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	now := uc.now()
	data.OTPExpiresAt = now.Add(uc.policy.TTL)
	data.ResendAvailableAt = now.Add(uc.policy.ResendCooldown)
	if err := uc.registrations.Save(ctx, *data); err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := uc.otpStore.Issue(ctx, ports.OTPPurposeRegistration, data.RegistrationID, code); err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := uc.writeRegistrationOTPEvent(ctx, *data, code, true); err != nil {
		uc.clearRegistration(ctx, data.RegistrationID)
		return nil, apperror.Wrap(err)
	}

	accepted := mapper.RegisterAcceptedFromRegistration(*data, now)
	return &accepted, nil
}

// Status returns the public pending-registration resource.
func (uc *RegisterUseCase) Status(ctx context.Context, registrationID uuid.UUID) (*identitydto.RegistrationStatus, error) {
	data, err := uc.registrations.GetByID(ctx, registrationID)
	if err != nil {
		if errors.Is(err, ports.ErrRegistrationNotFound) {
			return nil, newRegistrationNotFound()
		}
		return nil, apperror.Wrap(err)
	}
	if data == nil {
		return nil, newRegistrationNotFound()
	}

	status := mapper.RegistrationStatusFromData(*data, uc.now())
	return &status, nil
}

// findRegistration resolves the preferred registration id and falls back to
// the email index when the id is unknown or expired. A nil result means no
// live pending registration matched; callers choose the contract status (410
// for confirm, 404 for resend).
func (uc *RegisterUseCase) findRegistration(ctx context.Context, registrationID *uuid.UUID, email *string) (*ports.RegistrationData, error) {
	if registrationID != nil && *registrationID != uuid.Nil {
		data, err := uc.registrations.GetByID(ctx, *registrationID)
		if err == nil && data != nil {
			return data, nil
		}
		if err != nil && !errors.Is(err, ports.ErrRegistrationNotFound) {
			return nil, apperror.Wrap(err)
		}
	}

	if email != nil && strings.TrimSpace(*email) != "" {
		data, err := uc.registrations.GetByEmail(ctx, normalizeEmail(*email))
		if err == nil && data != nil {
			return data, nil
		}
		if err != nil && !errors.Is(err, ports.ErrRegistrationNotFound) {
			return nil, apperror.Wrap(err)
		}
	}

	return nil, nil
}

// clearRegistration removes the pending payload and its OTP keys. Deletion is
// best effort after a committed mutation: a leftover key is harmless because
// the account now exists and a duplicate confirm returns a conflict.
func (uc *RegisterUseCase) clearRegistration(ctx context.Context, registrationID uuid.UUID) {
	_ = uc.otpStore.Clear(ctx, ports.OTPPurposeRegistration, registrationID)
	_ = uc.registrations.Delete(ctx, registrationID)
}

func (uc *RegisterUseCase) writeRegistrationOTPEvent(ctx context.Context, data ports.RegistrationData, code string, resend bool) error {
	occurredAt := uc.now()
	messageID, err := id.New()
	if err != nil {
		return err
	}
	envelope := identityEventEnvelope{
		MessageID:    messageID.String(),
		EventType:    eventTypeRegistrationOTPRequested,
		EventVersion: identityEventVersion,
		OccurredAt:   occurredAt,
		Producer:     uc.producer,
		Locale:       string(i18n.FromContext(ctx)),
		Payload: registrationOTPPayload{
			RegistrationID: data.RegistrationID,
			OTP:            code,
			ExpiresAt:      data.OTPExpiresAt,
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
		Topic:     eventTypeRegistrationOTPRequested,
		Payload:   sharedrepos.JSONField(raw),
		Headers:   sharedrepos.JSONField([]byte("{}")),
		Status:    sharedrepos.OutboxStatusPending,
		CreatedAt: occurredAt,
		UpdatedAt: occurredAt,
	}

	return uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if auditErr := uc.audit.registrationRequested(txCtx, data.RegistrationID, resend); auditErr != nil {
			return auditErr
		}
		return uc.outbox.Create(txCtx, record)
	})
}

func normalizeOTPPolicy(policy ports.OTPPolicy) ports.OTPPolicy {
	if policy.Length <= 0 {
		policy.Length = defaultOTPLength
	}
	if policy.TTL <= 0 {
		policy.TTL = defaultOTPTTL
	}
	if policy.ResendCooldown <= 0 {
		policy.ResendCooldown = defaultOTPResendCooldown
	}
	if policy.MaxAttempts <= 0 {
		policy.MaxAttempts = defaultOTPMaxAttempts
	}
	return policy
}

func validateRegisterRequest(req identitydto.RegisterRequest, email string) error {
	if !looksLikeEmail(email) {
		return apperror.NewBadRequest(i18n.ValidationEmail)
	}
	passwordLength := utf8.RuneCountInString(req.Password)
	if passwordLength == 0 {
		return apperror.NewBadRequest(i18n.ValidationRequired, i18n.FieldLabelKey("password"))
	}
	if passwordLength < 8 || passwordLength > 128 {
		return apperror.NewBadRequest(i18n.ValidationPasswordComplexity, i18n.FieldLabelKey("password"))
	}
	if strings.TrimSpace(req.DisplayName) == "" {
		return apperror.NewBadRequest(i18n.ValidationRequired, i18n.FieldLabelKey("name"))
	}
	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		return apperror.NewBadRequest(i18n.ValidationRequired, i18n.FieldLabelKey("phoneNumber"))
	}
	if !phonePattern.MatchString(phone) {
		return apperror.NewBadRequest(i18n.ValidationParamInvalid, i18n.FieldLabelKey("phoneNumber"))
	}
	return nil
}

func looksLikeEmail(email string) bool {
	if email == "" || len(email) > 254 {
		return false
	}
	at := strings.IndexByte(email, '@')
	return at > 0 && at < len(email)-1 && !strings.ContainsAny(email, " \t\r\n")
}

func hasRegistrationIdentifier(registrationID *uuid.UUID, email *string) bool {
	if registrationID != nil && *registrationID != uuid.Nil {
		return true
	}
	return email != nil && strings.TrimSpace(*email) != ""
}

func isOTPCode(code string, length int) bool {
	if len(code) != length {
		return false
	}
	for _, digit := range code {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func newRegistrationNotFound() *apperror.Error {
	return apperror.NewNotFound(i18n.ErrorTitleNotFound)
}

func newRegistrationExpired() *apperror.Error {
	return identityerrors.NewRegistrationExpired()
}

// identityEventEnvelope mirrors contracts/asyncapi/asyncapi.yaml EventEnvelope.
// TraceID is optional and omitted when the request carries no trace context.
type identityEventEnvelope struct {
	MessageID    string    `json:"messageId"`
	EventType    string    `json:"eventType"`
	EventVersion int       `json:"eventVersion"`
	OccurredAt   time.Time `json:"occurredAt"`
	Producer     string    `json:"producer"`
	TraceID      string    `json:"traceId,omitempty"`
	Locale       string    `json:"locale,omitempty"`
	Payload      any       `json:"payload"`
}

type registrationOTPPayload struct {
	RegistrationID uuid.UUID `json:"registrationId"`
	OTP            string    `json:"otp"`
	ExpiresAt      time.Time `json:"expiresAt"`
}
