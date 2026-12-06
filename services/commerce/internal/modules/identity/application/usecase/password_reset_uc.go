package usecase

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	identityerrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/id"
)

const eventTypePasswordResetOTPRequested = "identity.password_reset_otp.requested"

// passwordResetOTPPayload matches IdentityPasswordResetOtpRequestedPayload in
// AsyncAPI. It carries the short-lived OTP but never the recipient address.
type passwordResetOTPPayload struct {
	AccountID uuid.UUID `json:"accountId"`
	OTP       string    `json:"otp"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// PasswordResetUseCaseDeps is the explicit dependency set of the reset flow.
type PasswordResetUseCaseDeps struct {
	UnitOfWork     sharedrepos.IUnitOfWork
	Accounts       repositories.AccountRepository
	PasswordResets ports.PasswordResetStore
	OTP            ports.OTPStore
	OTPGenerator   ports.OTPGenerator
	Passwords      ports.PasswordHasher
	Outbox         sharedrepos.OutboxRepository
	Writer         *PasswordWriter
	Policy         ports.OTPPolicy
	ResetTokenTTL  time.Duration
	Producer       string
	Now            func() time.Time
}

// PasswordResetUseCase implements forgot/resend/confirm/reset.
type PasswordResetUseCase struct {
	uow            sharedrepos.IUnitOfWork
	accounts       repositories.AccountRepository
	passwordResets ports.PasswordResetStore
	otpStore       ports.OTPStore
	otpGenerator   ports.OTPGenerator
	passwords      ports.PasswordHasher
	outbox         sharedrepos.OutboxRepository
	writer         *PasswordWriter
	policy         ports.OTPPolicy
	resetTokenTTL  time.Duration
	producer       string
	now            func() time.Time
}

// NewPasswordResetUseCase validates the dependency set.
func NewPasswordResetUseCase(deps PasswordResetUseCaseDeps) (*PasswordResetUseCase, error) {
	switch {
	case deps.UnitOfWork == nil:
		return nil, errors.New("identity: password reset use case requires a unit of work")
	case deps.Accounts == nil:
		return nil, errors.New("identity: password reset use case requires an account repository")
	case deps.PasswordResets == nil:
		return nil, errors.New("identity: password reset use case requires a reset token store")
	case deps.OTP == nil:
		return nil, errors.New("identity: password reset use case requires an otp store")
	case deps.OTPGenerator == nil:
		return nil, errors.New("identity: password reset use case requires an otp generator")
	case deps.Passwords == nil:
		return nil, errors.New("identity: password reset use case requires a password hasher")
	case deps.Outbox == nil:
		return nil, errors.New("identity: password reset use case requires an outbox repository")
	case deps.Writer == nil:
		return nil, errors.New("identity: password reset use case requires a password writer")
	case deps.ResetTokenTTL <= 0:
		return nil, errors.New("identity: password reset use case requires a positive reset-token TTL")
	}
	producer := strings.TrimSpace(deps.Producer)
	if producer == "" {
		producer = defaultEventProducer
	}
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &PasswordResetUseCase{
		uow:            deps.UnitOfWork,
		accounts:       deps.Accounts,
		passwordResets: deps.PasswordResets,
		otpStore:       deps.OTP,
		otpGenerator:   deps.OTPGenerator,
		passwords:      deps.Passwords,
		outbox:         deps.Outbox,
		writer:         deps.Writer,
		policy:         normalizeOTPPolicy(deps.Policy),
		resetTokenTTL:  deps.ResetTokenTTL,
		producer:       producer,
		now:            now,
	}, nil
}

// ForgotPassword always succeeds for an unknown or disabled email so the
// response cannot enumerate accounts. Only an ACTIVE account receives an OTP.
func (uc *PasswordResetUseCase) ForgotPassword(ctx context.Context, req identitydto.ForgotPasswordRequest) error {
	return uc.requestOTP(ctx, req.Email)
}

// ResendOTP applies the same anti-enumeration behaviour and cooldown as the
// first request.
func (uc *PasswordResetUseCase) ResendOTP(ctx context.Context, req identitydto.ResendForgotPasswordOTPRequest) error {
	return uc.requestOTP(ctx, req.Email)
}

func (uc *PasswordResetUseCase) requestOTP(ctx context.Context, email string) error {
	account, err := uc.accounts.GetByEmail(ctx, normalizeEmail(email))
	if err != nil && account != nil {
		return apperror.Wrap(err)
	}
	if account == nil || !account.IsActive() {
		return nil
	}

	inCooldown, err := uc.otpStore.InCooldown(ctx, ports.OTPPurposePasswordReset, account.ID)
	if err != nil {
		return apperror.Wrap(err)
	}
	if inCooldown {
		return apperror.NewTooManyRequest(i18n.ErrorRateLimitExceeded)
	}

	code, err := uc.otpGenerator.Generate(uc.policy.Length)
	if err != nil {
		return apperror.Wrap(err)
	}
	if err := uc.otpStore.Issue(ctx, ports.OTPPurposePasswordReset, account.ID, code); err != nil {
		return apperror.Wrap(err)
	}
	if err := uc.writeOTPEvent(ctx, account.ID, code); err != nil {
		_ = uc.otpStore.Clear(ctx, ports.OTPPurposePasswordReset, account.ID)
		return apperror.Wrap(err)
	}
	return nil
}

// ConfirmOTP verifies the reset OTP and issues a one-time reset token.
func (uc *PasswordResetUseCase) ConfirmOTP(ctx context.Context, req identitydto.ConfirmForgotPasswordOTPRequest) (*identitydto.ResetTokenResponse, error) {
	code := strings.TrimSpace(req.OTPCode)
	if code == "" {
		return nil, apperror.NewBadRequest(i18n.ValidationRequired, i18n.FieldLabelKey("otp"))
	}
	if !isOTPCode(code, uc.policy.Length) {
		return nil, apperror.NewBadRequest(i18n.ValidationLen, i18n.FieldLabelKey("otp"), strconv.Itoa(uc.policy.Length))
	}

	account, err := uc.accounts.GetByEmail(ctx, normalizeEmail(req.Email))
	if err != nil && account != nil {
		return nil, apperror.Wrap(err)
	}
	if account == nil || !account.IsActive() {
		return nil, identityerrors.NewOTPInvalid()
	}

	storedCode, err := uc.otpStore.GetCode(ctx, ports.OTPPurposePasswordReset, account.ID)
	if err != nil {
		if errors.Is(err, ports.ErrOTPNotFound) {
			return nil, identityerrors.NewOTPInvalid()
		}
		return nil, apperror.Wrap(err)
	}
	if subtle.ConstantTimeCompare([]byte(storedCode), []byte(code)) != 1 {
		if _, failureErr := uc.otpStore.RecordFailure(ctx, ports.OTPPurposePasswordReset, account.ID); failureErr != nil {
			return nil, apperror.Wrap(failureErr)
		}
		return nil, identityerrors.NewOTPInvalid()
	}

	if err := uc.otpStore.Clear(ctx, ports.OTPPurposePasswordReset, account.ID); err != nil {
		return nil, apperror.Wrap(err)
	}
	resetToken, err := id.New()
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := uc.passwordResets.SaveToken(ctx, resetToken.String(), account.ID); err != nil {
		return nil, apperror.Wrap(err)
	}
	return &identitydto.ResetTokenResponse{
		ResetToken:       resetToken.String(),
		ExpiresInSeconds: int(uc.resetTokenTTL.Seconds()),
	}, nil
}

// ResetPassword consumes the one-time token, stores the new hash and applies the
// logoutAllDevices session semantics.
func (uc *PasswordResetUseCase) ResetPassword(ctx context.Context, req identitydto.ResetPasswordRequest) error {
	if err := validateNewPassword(req.NewPassword); err != nil {
		return err
	}

	accountID, err := uc.passwordResets.TakeToken(ctx, strings.TrimSpace(req.ResetToken))
	if err != nil {
		if errors.Is(err, ports.ErrResetTokenNotFound) {
			return identityerrors.NewResetTokenInvalid()
		}
		return apperror.Wrap(err)
	}

	account, err := uc.accounts.GetByID(ctx, accountID)
	if err != nil && account != nil {
		return apperror.Wrap(err)
	}
	if account == nil || !account.IsActive() {
		return identityerrors.NewResetTokenInvalid()
	}

	passwordHash, err := uc.passwords.Hash(req.NewPassword)
	if err != nil {
		return apperror.Wrap(err)
	}
	return uc.writer.SetPassword(ctx, account.ID, passwordHash, req.LogoutAllDevices)
}

func (uc *PasswordResetUseCase) writeOTPEvent(ctx context.Context, accountID uuid.UUID, code string) error {
	occurredAt := uc.now()
	messageID, err := id.New()
	if err != nil {
		return err
	}
	envelope := identityEventEnvelope{
		MessageID:    messageID.String(),
		EventType:    eventTypePasswordResetOTPRequested,
		EventVersion: identityEventVersion,
		OccurredAt:   occurredAt,
		Producer:     uc.producer,
		Locale:       string(i18n.FromContext(ctx)),
		Payload: passwordResetOTPPayload{
			AccountID: accountID,
			OTP:       code,
			ExpiresAt: occurredAt.Add(uc.policy.TTL),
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
		Topic:     eventTypePasswordResetOTPRequested,
		Payload:   sharedrepos.JSONField(raw),
		Headers:   sharedrepos.JSONField([]byte("{}")),
		Status:    sharedrepos.OutboxStatusPending,
		CreatedAt: occurredAt,
		UpdatedAt: occurredAt,
	}
	return uc.uow.Execute(ctx, func(txCtx context.Context) error {
		return uc.outbox.Create(txCtx, record)
	})
}
