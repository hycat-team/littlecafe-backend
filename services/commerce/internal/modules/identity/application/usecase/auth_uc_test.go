package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	identityerrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

const testCodeVerifier = "test-code-verifier-0123456789012345678901234567890123456789"

type registerTestEnv struct {
	useCase       *RegisterUseCase
	clock         *testClock
	accounts      *fakeAccountRepository
	grants        *fakeRoleGrantRepository
	sessions      *fakeRefreshSessionRepository
	registrations *fakeRegistrationStore
	otp           *fakeOTPStore
	outbox        *fakeOutboxRepository
	tokens        *fakeTokenService
	audit         *fakeAuditRecorder
	uow           *fakeUnitOfWork
	otpGen        *fakeOTPGenerator
}

func newRegisterTestEnv(t *testing.T, codes ...string) *registerTestEnv {
	t.Helper()

	clock := newTestClock()
	uow := &fakeUnitOfWork{}
	policy := ports.OTPPolicy{
		Length:         6,
		TTL:            15 * time.Minute,
		ResendCooldown: time.Minute,
		MaxAttempts:    5,
	}
	env := &registerTestEnv{
		clock:         clock,
		accounts:      newFakeAccountRepository(),
		grants:        newFakeRoleGrantRepository(),
		sessions:      newFakeRefreshSessionRepository(),
		registrations: newFakeRegistrationStore(),
		otp:           newFakeOTPStore(clock, policy),
		uow:           uow,
		tokens:        newFakeTokenService(),
		otpGen:        newFakeOTPGenerator(codes...),
	}
	env.outbox = newFakeOutboxRepository(uow)
	env.audit = newFakeAuditRecorder(uow)

	useCase, err := NewRegisterUseCase(RegisterUseCaseDeps{
		UnitOfWork:      uow,
		Accounts:        env.accounts,
		RoleGrants:      env.grants,
		RefreshSessions: env.sessions,
		Registrations:   env.registrations,
		OTP:             env.otp,
		Outbox:          env.outbox,
		Passwords:       fakePasswordHasher{},
		OTPGenerator:    env.otpGen,
		Tokens:          env.tokens,
		Audit:           env.audit,
		Policy:          policy,
		Producer:        "commerce",
		Now:             clock.Now,
	})
	if err != nil {
		t.Fatalf("NewRegisterUseCase: %v", err)
	}
	env.useCase = useCase
	return env
}

func validRegisterRequest(email string) identitydto.RegisterRequest {
	return identitydto.RegisterRequest{
		Email:       email,
		Password:    "Str0ng-Pass!",
		DisplayName: "Guardian One",
		Phone:       "0901234567",
	}
}

func testStringPtr(value string) *string { return &value }

func testUUIDPtr(value uuid.UUID) *uuid.UUID { return &value }

func requireAppError(t *testing.T, err error, status int, code string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		t.Fatalf("error type = %T, want *apperror.Error (%v)", err, err)
	}
	if appErr.Status != status {
		t.Fatalf("status = %d, want %d (%v)", appErr.Status, status, err)
	}
	if code != "" && appErr.Code != code {
		t.Fatalf("code = %q, want %q", appErr.Code, code)
	}
}

func decodeEvent(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var envelope map[string]any
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatalf("decode event envelope: %v", err)
	}
	return envelope
}

func assertNoPII(t *testing.T, raw string, secrets ...string) {
	t.Helper()
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		if strings.Contains(raw, secret) {
			t.Fatalf("payload contains forbidden value %q: %s", secret, raw)
		}
	}
}

func TestRegisterStoresPendingRegistrationAndWritesEventEnvelope(t *testing.T) {
	env := newRegisterTestEnv(t, "111111")
	ctx := context.Background()
	req := validRegisterRequest("Guardian.One@Example.com")
	req.DisplayName = "  Guardian One  "

	accepted, err := env.useCase.Register(ctx, req)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	if accepted.RegistrationID == uuid.Nil {
		t.Fatal("registration id must be set")
	}
	if accepted.MaskedEmail != "g***@example.com" {
		t.Fatalf("masked email = %q, want g***@example.com", accepted.MaskedEmail)
	}
	if accepted.OTPExpiresInSeconds != 900 {
		t.Fatalf("otp expiry = %d, want 900", accepted.OTPExpiresInSeconds)
	}
	if accepted.ResendAvailableInSeconds != 60 {
		t.Fatalf("resend availability = %d, want 60", accepted.ResendAvailableInSeconds)
	}
	wantLocation := identitydto.RegistrationStatusPathPrefix + accepted.RegistrationID.String()
	if accepted.Location() != wantLocation {
		t.Fatalf("location = %q, want %q", accepted.Location(), wantLocation)
	}
	if got := len(env.accounts.byID); got != 0 {
		t.Fatalf("accounts created before confirm = %d, want 0", got)
	}

	data, err := env.registrations.GetByID(ctx, accepted.RegistrationID)
	if err != nil {
		t.Fatalf("pending registration missing: %v", err)
	}
	if data.Email != "guardian.one@example.com" {
		t.Fatalf("stored email = %q, want normalized lower case", data.Email)
	}
	if data.DisplayName != "Guardian One" {
		t.Fatalf("display name = %q, want trimmed value", data.DisplayName)
	}
	if data.PasswordHash != fakePasswordPrefix+req.Password {
		t.Fatal("password must be hashed by the PasswordHasher port")
	}
	if want := env.clock.Now().Add(15 * time.Minute); !data.OTPExpiresAt.Equal(want) {
		t.Fatalf("otp expiry = %s, want %s", data.OTPExpiresAt, want)
	}
	if want := env.clock.Now().Add(time.Minute); !data.ResendAvailableAt.Equal(want) {
		t.Fatalf("resend available = %s, want %s", data.ResendAvailableAt, want)
	}
	if code := env.otp.codeFor(accepted.RegistrationID); code != "111111" {
		t.Fatalf("stored otp = %q, want 111111", code)
	}
	if len(env.otpGen.lengths) != 1 || env.otpGen.lengths[0] != 6 {
		t.Fatalf("otp length requests = %v, want [6]", env.otpGen.lengths)
	}

	if len(env.outbox.records) != 1 {
		t.Fatalf("outbox records = %d, want 1", len(env.outbox.records))
	}
	record := env.outbox.records[0]
	if record.Topic != eventTypeRegistrationOTPRequested {
		t.Fatalf("topic = %q, want %q", record.Topic, eventTypeRegistrationOTPRequested)
	}
	if !env.outbox.createdInTx[0] {
		t.Fatal("outbox record must be written inside the unit of work")
	}
	if env.uow.calls != 1 {
		t.Fatalf("unit of work calls = %d, want 1", env.uow.calls)
	}

	envelope := decodeEvent(t, record.Payload)
	if _, err := uuid.Parse(envelope["messageId"].(string)); err != nil {
		t.Fatalf("messageId is not a uuid: %v", err)
	}
	if envelope["eventType"] != eventTypeRegistrationOTPRequested {
		t.Fatalf("eventType = %v", envelope["eventType"])
	}
	if envelope["eventVersion"] != float64(1) {
		t.Fatalf("eventVersion = %v, want 1", envelope["eventVersion"])
	}
	if envelope["producer"] != "commerce" {
		t.Fatalf("producer = %v, want commerce", envelope["producer"])
	}
	if envelope["locale"] != "vi" {
		t.Fatalf("locale = %v, want vi", envelope["locale"])
	}
	if _, err := time.Parse(time.RFC3339Nano, envelope["occurredAt"].(string)); err != nil {
		t.Fatalf("occurredAt is not RFC3339: %v", err)
	}

	payload, ok := envelope["payload"].(map[string]any)
	if !ok {
		t.Fatalf("payload type = %T", envelope["payload"])
	}
	if payload["registrationId"] != accepted.RegistrationID.String() {
		t.Fatalf("payload registrationId = %v", payload["registrationId"])
	}
	if payload["otp"] != "111111" {
		t.Fatalf("payload otp = %v", payload["otp"])
	}
	if _, err := time.Parse(time.RFC3339Nano, payload["expiresAt"].(string)); err != nil {
		t.Fatalf("payload expiresAt is not RFC3339: %v", err)
	}
	if len(payload) != 3 {
		t.Fatalf("payload keys = %v, want registrationId/otp/expiresAt only", payload)
	}
	rawEvent := string(record.Payload)
	assertNoPII(t, rawEvent, req.Email, req.Phone, req.Password)

	if len(env.audit.entries) != 1 {
		t.Fatalf("audit entries = %d, want 1", len(env.audit.entries))
	}
	entry := env.audit.entries[0]
	if entry.Action != auditActionRegistrationRequest || entry.TargetType != "registration" {
		t.Fatalf("audit entry = %+v", entry)
	}
	if entry.TargetID != accepted.RegistrationID.String() || entry.ActorID != "" {
		t.Fatalf("audit actor/target = %q/%q", entry.ActorID, entry.TargetID)
	}
	if !env.audit.inTx[0] {
		t.Fatal("register audit must be written inside the unit of work")
	}
	detailJSON, err := json.Marshal(entry.Detail)
	if err != nil {
		t.Fatalf("marshal audit detail: %v", err)
	}
	assertNoPII(t, string(detailJSON), req.Email, req.Phone)
}

func TestRegisterOverwritesPendingRegistrationAndKeepsID(t *testing.T) {
	env := newRegisterTestEnv(t, "111111", "222222")
	ctx := context.Background()
	req := validRegisterRequest("guardian@example.com")

	first, err := env.useCase.Register(ctx, req)
	if err != nil {
		t.Fatalf("first Register: %v", err)
	}

	// A failed attempt proves the overwrite resets the attempt counter.
	_, err = env.useCase.ConfirmOTP(ctx, identitydto.ConfirmRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(first.RegistrationID),
		OTPCode:        "000000",
	})
	requireAppError(t, err, 400, "IDENTITY_0011")
	if attempts, _ := env.otp.Attempts(ctx, ports.OTPPurposeRegistration, first.RegistrationID); attempts != 1 {
		t.Fatalf("attempts before overwrite = %d, want 1", attempts)
	}

	env.clock.Advance(61 * time.Second)
	secondReq := identitydto.RegisterRequest{
		Email:       "GUARDIAN@example.com",
		Password:    "N3w-Password!",
		DisplayName: "Guardian Two",
		Phone:       "0912345678",
	}
	second, err := env.useCase.Register(ctx, secondReq)
	if err != nil {
		t.Fatalf("second Register: %v", err)
	}
	if second.RegistrationID != first.RegistrationID {
		t.Fatalf("registration id = %s, want stable %s", second.RegistrationID, first.RegistrationID)
	}

	data, err := env.registrations.GetByID(ctx, first.RegistrationID)
	if err != nil {
		t.Fatalf("pending registration missing: %v", err)
	}
	if data.DisplayName != "Guardian Two" || data.Phone != "0912345678" {
		t.Fatalf("pending payload not overwritten: %+v", data)
	}
	if data.PasswordHash != fakePasswordPrefix+secondReq.Password {
		t.Fatal("pending password hash not overwritten")
	}
	if code := env.otp.codeFor(first.RegistrationID); code != "222222" {
		t.Fatalf("otp = %q, want new 222222", code)
	}
	if attempts, _ := env.otp.Attempts(ctx, ports.OTPPurposeRegistration, first.RegistrationID); attempts != 0 {
		t.Fatalf("attempts after overwrite = %d, want 0", attempts)
	}
	if len(env.accounts.byID) != 0 {
		t.Fatal("overwrite must not create an account")
	}
	if len(env.outbox.records) != 2 {
		t.Fatalf("outbox records = %d, want 2", len(env.outbox.records))
	}
	if len(env.audit.entries) != 2 || env.audit.entries[1].Detail["resend"] != false {
		t.Fatalf("second registration audit = %+v", env.audit.entries)
	}
}

func TestRegisterRejectsRependingDuringOTPCooldown(t *testing.T) {
	env := newRegisterTestEnv(t, "111111", "222222")
	ctx := context.Background()
	req := validRegisterRequest("guardian@example.com")

	first, err := env.useCase.Register(ctx, req)
	if err != nil {
		t.Fatalf("first Register: %v", err)
	}

	_, err = env.useCase.Register(ctx, identitydto.RegisterRequest{
		Email:       "GUARDIAN@example.com",
		Password:    "N3w-Password!",
		DisplayName: "Guardian Two",
		Phone:       "0912345678",
	})
	requireAppError(t, err, 429, "")
	if len(env.outbox.records) != 1 || len(env.audit.entries) != 1 || len(env.registrations.byID) != 1 {
		t.Fatalf("cooldown rejection wrote pending/outbox/audit: %d/%d/%d", len(env.registrations.byID), len(env.outbox.records), len(env.audit.entries))
	}
	if code := env.otp.codeFor(first.RegistrationID); code != "111111" {
		t.Fatalf("otp during cooldown = %q, want original 111111", code)
	}

	env.clock.Advance(59 * time.Second)
	_, err = env.useCase.Register(ctx, req)
	requireAppError(t, err, 429, "")

	env.clock.Advance(2 * time.Second)
	second, err := env.useCase.Register(ctx, identitydto.RegisterRequest{
		Email:       "guardian@example.com",
		Password:    "N3w-Password!",
		DisplayName: "Guardian Two",
		Phone:       "0912345678",
	})
	if err != nil {
		t.Fatalf("Register after cooldown: %v", err)
	}
	if second.RegistrationID != first.RegistrationID {
		t.Fatalf("registration id = %s, want stable %s", second.RegistrationID, first.RegistrationID)
	}
	if code := env.otp.codeFor(first.RegistrationID); code != "222222" {
		t.Fatalf("otp after cooldown = %q, want 222222", code)
	}
	if len(env.outbox.records) != 2 || len(env.audit.entries) != 2 {
		t.Fatalf("outbox/audit after cooldown = %d/%d, want 2/2", len(env.outbox.records), len(env.audit.entries))
	}
	if len(env.accounts.byID) != 0 {
		t.Fatal("re-registration must not create an account")
	}
}

func TestRegisterRejectsExistingAccount(t *testing.T) {
	env := newRegisterTestEnv(t, "111111")
	ctx := context.Background()
	existing, err := entities.NewAccount("guardian@example.com", "Existing", nil, nil)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	env.accounts.put(existing)

	req := validRegisterRequest(" Guardian@Example.com ")
	_, err = env.useCase.Register(ctx, req)
	requireAppError(t, err, 409, "IDENTITY_0001")

	if len(env.registrations.byID) != 0 || len(env.outbox.records) != 0 || env.uow.calls != 0 {
		t.Fatal("duplicate registration must not write pending data, outbox or audit")
	}
}

func TestRegisterValidatesRequiredFields(t *testing.T) {
	env := newRegisterTestEnv(t, "111111")
	ctx := context.Background()

	cases := map[string]identitydto.RegisterRequest{
		"email":        {Email: "not-an-email", Password: "Str0ng-Pass!", DisplayName: "Name", Phone: "0901234567"},
		"password":     {Email: "a@example.com", Password: "", DisplayName: "Name", Phone: "0901234567"},
		"displayName":  {Email: "a@example.com", Password: "Str0ng-Pass!", DisplayName: " ", Phone: "0901234567"},
		"phone":        {Email: "a@example.com", Password: "Str0ng-Pass!", DisplayName: "Name", Phone: " "},
		"phone-format": {Email: "a@example.com", Password: "Str0ng-Pass!", DisplayName: "Name", Phone: "+12a4567890"},
	}
	for name, req := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := env.useCase.Register(ctx, req)
			requireAppError(t, err, 400, "")
		})
	}
	if env.uow.calls != 0 || len(env.outbox.records) != 0 {
		t.Fatal("invalid input must not write outbox or run a transaction")
	}
}

func TestConfirmAndResendValidateIdentifiersAndOTPFormat(t *testing.T) {
	env := newRegisterTestEnv(t, "111111")
	ctx := context.Background()

	_, err := env.useCase.ConfirmOTP(ctx, identitydto.ConfirmRegistrationOTPRequest{OTPCode: "111111"})
	requireAppError(t, err, 400, "")

	_, err = env.useCase.ResendOTP(ctx, identitydto.ResendRegistrationOTPRequest{})
	requireAppError(t, err, 400, "")

	accepted, err := env.useCase.Register(ctx, validRegisterRequest("guardian@example.com"))
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	_, err = env.useCase.ConfirmOTP(ctx, identitydto.ConfirmRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(accepted.RegistrationID),
		OTPCode:        "abc",
	})
	requireAppError(t, err, 400, "")
	attempts, _ := env.otp.Attempts(ctx, ports.OTPPurposeRegistration, accepted.RegistrationID)
	if attempts != 0 {
		t.Fatalf("malformed otp attempts = %d, want 0", attempts)
	}
}

func TestConfirmCreatesGuardianAccountAndAutoLogin(t *testing.T) {
	env := newRegisterTestEnv(t, "123456")
	ctx := context.Background()
	req := validRegisterRequest("guardian@example.com")

	accepted, err := env.useCase.Register(ctx, req)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	result, err := env.useCase.ConfirmOTP(ctx, identitydto.ConfirmRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(accepted.RegistrationID),
		OTPCode:        "123456",
	})
	if err != nil {
		t.Fatalf("ConfirmOTP: %v", err)
	}

	if result.TokenType != "Bearer" || result.AccessToken != "access-token" || result.RefreshToken != "refresh-token" {
		t.Fatalf("token response = %+v", result)
	}
	if result.AccessTokenExpiresInSeconds != 900 || result.RefreshTokenExpiresInSeconds != 2592000 {
		t.Fatalf("token TTLs = %d/%d", result.AccessTokenExpiresInSeconds, result.RefreshTokenExpiresInSeconds)
	}
	if result.Account.Email != "guardian@example.com" || result.Account.DisplayName != "Guardian One" {
		t.Fatalf("account snapshot = %+v", result.Account)
	}
	if result.Account.Phone == nil || *result.Account.Phone != "0901234567" {
		t.Fatalf("account phone = %v", result.Account.Phone)
	}
	if len(result.Account.Roles) != 1 || result.Account.Roles[0].Role != roleslug.Guardian || result.Account.Roles[0].BranchID != nil {
		t.Fatalf("account roles = %+v", result.Account.Roles)
	}

	if len(env.accounts.byID) != 1 {
		t.Fatalf("accounts = %d, want 1", len(env.accounts.byID))
	}
	account := env.accounts.byID[result.Account.ID]
	if account == nil {
		t.Fatal("created account not stored")
	}
	if account.Status != constants.AccountStatusActive {
		t.Fatalf("account status = %q, want ACTIVE", account.Status)
	}
	if account.PasswordHash == nil || *account.PasswordHash != fakePasswordPrefix+req.Password {
		t.Fatal("account password hash must come from the pending registration")
	}
	if account.Email != "guardian@example.com" {
		t.Fatalf("account email = %q", account.Email)
	}

	if len(env.grants.grants) != 1 {
		t.Fatalf("grants = %d, want 1", len(env.grants.grants))
	}
	grant := env.grants.grants[0]
	if grant.AccountID != account.ID || grant.RoleSlug != roleslug.Guardian || grant.BranchID != nil || !grant.IsActive() {
		t.Fatalf("guardian grant = %+v", grant)
	}

	if len(env.sessions.byID) != 1 {
		t.Fatalf("refresh sessions = %d, want 1", len(env.sessions.byID))
	}
	session := env.sessions.byDigest["refresh-digest"]
	if session == nil || session.AccountID != account.ID {
		t.Fatalf("refresh session = %+v", session)
	}
	if session.FamilyID == uuid.Nil {
		t.Fatal("refresh session family id must be set")
	}

	if env.tokens.signCalls != 1 || env.tokens.refreshCalls != 1 {
		t.Fatalf("token calls = %d/%d, want 1/1", env.tokens.signCalls, env.tokens.refreshCalls)
	}
	if env.tokens.lastAccessInput.AccountID != account.ID || env.tokens.lastAccessInput.TokenVersion != 0 {
		t.Fatalf("access token input = %+v", env.tokens.lastAccessInput)
	}
	if len(env.tokens.lastAccessInput.Roles) != 1 || env.tokens.lastAccessInput.Roles[0].Role != roleslug.Guardian {
		t.Fatalf("access token roles = %+v", env.tokens.lastAccessInput.Roles)
	}

	if len(env.audit.entries) != 2 {
		t.Fatalf("audit entries = %d, want 2", len(env.audit.entries))
	}
	confirmAudit := env.audit.entries[1]
	if confirmAudit.Action != auditActionRegistrationConfirm || confirmAudit.ActorID != account.ID.String() || confirmAudit.TargetID != account.ID.String() {
		t.Fatalf("confirm audit = %+v", confirmAudit)
	}
	detailJSON, _ := json.Marshal(confirmAudit.Detail)
	assertNoPII(t, string(detailJSON), req.Email, req.Phone, req.Password)

	if len(env.outbox.createdInTx) != 1 || !env.outbox.createdInTx[0] {
		t.Fatalf("register outbox transaction flags = %v", env.outbox.createdInTx)
	}
	if len(env.audit.inTx) != 2 || !env.audit.inTx[0] || !env.audit.inTx[1] {
		t.Fatalf("audit transaction flags = %v", env.audit.inTx)
	}
	if env.uow.calls != 2 {
		t.Fatalf("unit of work calls = %d, want 2", env.uow.calls)
	}

	if len(env.registrations.byID) != 0 {
		t.Fatal("pending registration must be removed after confirm")
	}
	if _, err := env.otp.GetCode(ctx, ports.OTPPurposeRegistration, accepted.RegistrationID); !errors.Is(err, ports.ErrOTPNotFound) {
		t.Fatalf("otp after confirm = %v, want not found", err)
	}

	_, err = env.useCase.ConfirmOTP(ctx, identitydto.ConfirmRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(accepted.RegistrationID),
		OTPCode:        "123456",
	})
	requireAppError(t, err, 410, "")
}

func TestConfirmRejectsWrongOTPAndStopsAfterMaxAttempts(t *testing.T) {
	env := newRegisterTestEnv(t, "111111", "222222")
	ctx := context.Background()
	accepted, err := env.useCase.Register(ctx, validRegisterRequest("guardian@example.com"))
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	for attempt := 1; attempt <= 5; attempt++ {
		_, err = env.useCase.ConfirmOTP(ctx, identitydto.ConfirmRegistrationOTPRequest{
			RegistrationID: testUUIDPtr(accepted.RegistrationID),
			OTPCode:        "000000",
		})
		requireAppError(t, err, 400, "IDENTITY_0011")
	}
	if len(env.accounts.byID) != 0 {
		t.Fatal("wrong OTP must never create an account")
	}
	if code := env.otp.codeFor(accepted.RegistrationID); code != "" {
		t.Fatalf("otp after five failures = %q, want cleared", code)
	}

	_, err = env.useCase.ConfirmOTP(ctx, identitydto.ConfirmRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(accepted.RegistrationID),
		OTPCode:        "111111",
	})
	requireAppError(t, err, 410, "")

	env.clock.Advance(61 * time.Second)
	resent, err := env.useCase.ResendOTP(ctx, identitydto.ResendRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(accepted.RegistrationID),
	})
	if err != nil {
		t.Fatalf("ResendOTP after max attempts: %v", err)
	}
	if resent.RegistrationID != accepted.RegistrationID {
		t.Fatalf("resend registration id = %s", resent.RegistrationID)
	}
	if code := env.otp.codeFor(accepted.RegistrationID); code != "222222" {
		t.Fatalf("new otp = %q, want 222222", code)
	}

	_, err = env.useCase.ConfirmOTP(ctx, identitydto.ConfirmRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(accepted.RegistrationID),
		OTPCode:        "222222",
	})
	if err != nil {
		t.Fatalf("confirm with resent OTP: %v", err)
	}
	if len(env.accounts.byID) != 1 {
		t.Fatalf("accounts = %d, want 1", len(env.accounts.byID))
	}
}

func TestConfirmRejectsExpiredOTP(t *testing.T) {
	env := newRegisterTestEnv(t, "111111")
	ctx := context.Background()
	accepted, err := env.useCase.Register(ctx, validRegisterRequest("guardian@example.com"))
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	env.clock.Advance(15 * time.Minute)
	_, err = env.useCase.ConfirmOTP(ctx, identitydto.ConfirmRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(accepted.RegistrationID),
		OTPCode:        "111111",
	})
	requireAppError(t, err, 410, "")
	if len(env.accounts.byID) != 0 {
		t.Fatal("expired OTP must not create an account")
	}
}

func TestRegistrationStatusDerivesPendingAndExpired(t *testing.T) {
	env := newRegisterTestEnv(t, "111111")
	ctx := context.Background()
	accepted, err := env.useCase.Register(ctx, validRegisterRequest("guardian@example.com"))
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	status, err := env.useCase.Status(ctx, accepted.RegistrationID)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if status.Status != identitydto.RegistrationStatePending || status.OTPExpiresInSeconds != 900 || status.ResendAvailableInSeconds != 60 {
		t.Fatalf("initial status = %+v", status)
	}

	env.clock.Advance(10 * time.Minute)
	status, err = env.useCase.Status(ctx, accepted.RegistrationID)
	if err != nil {
		t.Fatalf("Status after 10m: %v", err)
	}
	if status.Status != identitydto.RegistrationStatePending || status.OTPExpiresInSeconds != 300 || status.ResendAvailableInSeconds != 0 {
		t.Fatalf("10m status = %+v", status)
	}

	env.clock.Advance(5*time.Minute + 30*time.Second)
	status, err = env.useCase.Status(ctx, accepted.RegistrationID)
	if err != nil {
		t.Fatalf("Status after expiry: %v", err)
	}
	if status.Status != identitydto.RegistrationStateExpired || status.OTPExpiresInSeconds != 0 || status.ResendAvailableInSeconds != 0 {
		t.Fatalf("expired status = %+v", status)
	}

	_, err = env.useCase.Status(ctx, uuid.New())
	requireAppError(t, err, 404, "")
}

func TestResendRejectsCooldownThenIssuesNewOTP(t *testing.T) {
	env := newRegisterTestEnv(t, "111111", "222222")
	ctx := context.Background()
	accepted, err := env.useCase.Register(ctx, validRegisterRequest("guardian@example.com"))
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	_, err = env.useCase.ResendOTP(ctx, identitydto.ResendRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(accepted.RegistrationID),
	})
	requireAppError(t, err, 429, "")
	if len(env.outbox.records) != 1 {
		t.Fatalf("outbox after rejected resend = %d, want 1", len(env.outbox.records))
	}

	env.clock.Advance(59 * time.Second)
	_, err = env.useCase.ResendOTP(ctx, identitydto.ResendRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(accepted.RegistrationID),
	})
	requireAppError(t, err, 429, "")

	env.clock.Advance(2 * time.Second)
	resent, err := env.useCase.ResendOTP(ctx, identitydto.ResendRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(accepted.RegistrationID),
	})
	if err != nil {
		t.Fatalf("ResendOTP after cooldown: %v", err)
	}
	if resent.OTPExpiresInSeconds != 900 || resent.ResendAvailableInSeconds != 60 {
		t.Fatalf("resent policy = %+v", resent)
	}
	if code := env.otp.codeFor(accepted.RegistrationID); code != "222222" {
		t.Fatalf("resent otp = %q, want 222222", code)
	}
	if len(env.outbox.records) != 2 {
		t.Fatalf("outbox records = %d, want 2", len(env.outbox.records))
	}
	if !env.outbox.createdInTx[0] || !env.outbox.createdInTx[1] {
		t.Fatalf("resend outbox transaction flags = %v", env.outbox.createdInTx)
	}
	if len(env.audit.entries) != 2 || env.audit.entries[1].Detail["resend"] != true {
		t.Fatalf("resend audit = %+v", env.audit.entries)
	}

	// Re-read the latest envelope: it must reference the new code and still
	// carry no PII.
	latest := decodeEvent(t, env.outbox.records[1].Payload)
	payload, ok := latest["payload"].(map[string]any)
	if !ok || payload["otp"] != "222222" {
		t.Fatalf("resend payload = %v", latest["payload"])
	}
	assertNoPII(t, string(env.outbox.records[1].Payload), "guardian@example.com", "0901234567", "Str0ng-Pass!")

	// The old code is invalid; the new one succeeds.
	_, err = env.useCase.ConfirmOTP(ctx, identitydto.ConfirmRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(accepted.RegistrationID),
		OTPCode:        "111111",
	})
	requireAppError(t, err, 400, "IDENTITY_0011")

	_, err = env.useCase.ConfirmOTP(ctx, identitydto.ConfirmRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(accepted.RegistrationID),
		OTPCode:        "222222",
	})
	if err != nil {
		t.Fatalf("confirm with resent OTP: %v", err)
	}
	if len(env.accounts.byID) != 1 {
		t.Fatalf("accounts = %d, want 1", len(env.accounts.byID))
	}
}

func TestResendAndConfirmFallBackToEmail(t *testing.T) {
	env := newRegisterTestEnv(t, "111111", "222222")
	ctx := context.Background()
	req := validRegisterRequest("Guardian@Example.com")
	accepted, err := env.useCase.Register(ctx, req)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	env.clock.Advance(61 * time.Second)
	resent, err := env.useCase.ResendOTP(ctx, identitydto.ResendRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(uuid.New()),
		Email:          testStringPtr("GUARDIAN@example.com"),
	})
	if err != nil {
		t.Fatalf("ResendOTP email fallback: %v", err)
	}
	if resent.RegistrationID != accepted.RegistrationID {
		t.Fatalf("fallback registration id = %s, want %s", resent.RegistrationID, accepted.RegistrationID)
	}

	result, err := env.useCase.ConfirmOTP(ctx, identitydto.ConfirmRegistrationOTPRequest{
		Email:   testStringPtr("guardian@EXAMPLE.com"),
		OTPCode: "222222",
	})
	if err != nil {
		t.Fatalf("ConfirmOTP email fallback: %v", err)
	}
	if result.Account.Email != "guardian@example.com" {
		t.Fatalf("account email = %q", result.Account.Email)
	}
}

func TestConfirmRejectsDuplicateEmailAfterPendingRegistration(t *testing.T) {
	env := newRegisterTestEnv(t, "111111")
	ctx := context.Background()
	req := validRegisterRequest("guardian@example.com")
	accepted, err := env.useCase.Register(ctx, req)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	existing, err := entities.NewAccount("guardian@example.com", "Race Winner", nil, nil)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	env.accounts.put(existing)

	_, err = env.useCase.ConfirmOTP(ctx, identitydto.ConfirmRegistrationOTPRequest{
		RegistrationID: testUUIDPtr(accepted.RegistrationID),
		OTPCode:        "111111",
	})
	requireAppError(t, err, 409, "IDENTITY_0001")
	if len(env.grants.grants) != 0 || len(env.sessions.byID) != 0 {
		t.Fatal("duplicate email must not create grant or session")
	}
	if len(env.registrations.byID) != 0 {
		t.Fatal("duplicate email must remove the pending registration")
	}
	if env.uow.calls != 1 {
		t.Fatalf("unit of work calls = %d, want 1", env.uow.calls)
	}
}

// --- Login -----------------------------------------------------------------

type loginTestEnv struct {
	useCase  *LoginUseCase
	accounts *fakeAccountRepository
	grants   *fakeRoleGrantRepository
	sessions *fakeRefreshSessionRepository
	tokens   *fakeTokenService
	audit    *fakeAuditRecorder
	uow      *fakeUnitOfWork
}

func newLoginTestEnv(t *testing.T) *loginTestEnv {
	t.Helper()

	uow := &fakeUnitOfWork{}
	env := &loginTestEnv{
		accounts: newFakeAccountRepository(),
		grants:   newFakeRoleGrantRepository(),
		sessions: newFakeRefreshSessionRepository(uow),
		tokens:   newFakeTokenService(),
		audit:    newFakeAuditRecorder(uow),
		uow:      uow,
	}

	useCase, err := NewLoginUseCase(LoginUseCaseDeps{
		UnitOfWork:      uow,
		Accounts:        env.accounts,
		RoleGrants:      env.grants,
		RefreshSessions: env.sessions,
		Passwords:       fakePasswordHasher{},
		Tokens:          env.tokens,
		Audit:           env.audit,
	})
	if err != nil {
		t.Fatalf("NewLoginUseCase: %v", err)
	}
	env.useCase = useCase
	return env
}

func (env *loginTestEnv) seedAccount(t *testing.T, email, password string, status constants.AccountStatus) *entities.Account {
	t.Helper()

	var passwordHash *string
	if password != "" {
		hash, err := fakePasswordHasher{}.Hash(password)
		if err != nil {
			t.Fatalf("hash password: %v", err)
		}
		passwordHash = &hash
	}
	account, err := entities.NewAccount(normalizeEmail(email), "Guardian One", passwordHash, testStringPtr("0901234567"))
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	account.Status = status
	env.accounts.put(account)
	return account
}

func (env *loginTestEnv) seedGrant(t *testing.T, accountID uuid.UUID, role roleslug.RoleSlug, branchID *uuid.UUID, revokedAt *time.Time) *entities.RoleGrant {
	t.Helper()

	grant, err := entities.NewRoleGrant(accountID, role, branchID, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	grant.RevokedAt = revokedAt
	env.grants.grants = append(env.grants.grants, grant)
	return grant
}

func TestLoginReturnsTokenResponseAndWritesSessionWithAudit(t *testing.T) {
	env := newLoginTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "Guardian@Example.com", "Str0ng-Pass!", constants.AccountStatusActive)
	branchID := uuid.New()
	env.seedGrant(t, account.ID, roleslug.Guardian, nil, nil)
	env.seedGrant(t, account.ID, roleslug.Staff, testUUIDPtr(branchID), nil)
	revokedAt := time.Now().UTC()
	env.seedGrant(t, account.ID, roleslug.Manager, testUUIDPtr(branchID), &revokedAt)

	result, err := env.useCase.Login(ctx, identitydto.LoginRequest{
		Email:    "  GUARDIAN@example.com ",
		Password: "Str0ng-Pass!",
	})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	if result.TokenType != "Bearer" || result.AccessToken != "access-token" || result.RefreshToken != "refresh-token" {
		t.Fatalf("token response = %+v", result)
	}
	if result.AccessTokenExpiresInSeconds != 900 || result.RefreshTokenExpiresInSeconds != 2592000 {
		t.Fatalf("token TTLs = %d/%d", result.AccessTokenExpiresInSeconds, result.RefreshTokenExpiresInSeconds)
	}
	if result.Account.ID != account.ID || result.Account.Email != "guardian@example.com" || result.Account.DisplayName != "Guardian One" {
		t.Fatalf("account snapshot = %+v", result.Account)
	}
	if len(result.Account.Roles) != 2 {
		t.Fatalf("active roles = %+v, want guardian + staff only", result.Account.Roles)
	}
	var sawGuardian, sawStaff bool
	for _, role := range result.Account.Roles {
		switch role.Role {
		case roleslug.Guardian:
			sawGuardian = true
			if role.BranchID != nil {
				t.Fatalf("guardian role = %+v", role)
			}
		case roleslug.Staff:
			sawStaff = true
			if role.BranchID == nil || *role.BranchID != branchID {
				t.Fatalf("staff role = %+v", role)
			}
		default:
			t.Fatalf("revoked or unexpected role in token response = %+v", role)
		}
	}
	if !sawGuardian || !sawStaff {
		t.Fatalf("active roles = %+v, want guardian and staff", result.Account.Roles)
	}

	if env.tokens.signCalls != 1 || env.tokens.refreshCalls != 1 {
		t.Fatalf("token calls = %d/%d, want 1/1", env.tokens.signCalls, env.tokens.refreshCalls)
	}
	input := env.tokens.lastAccessInput
	if input.AccountID != account.ID || input.Email != "guardian@example.com" || input.TokenVersion != account.TokenVersion {
		t.Fatalf("access token input = %+v", input)
	}
	if len(input.Roles) != 2 {
		t.Fatalf("access token roles = %+v, want guardian + staff", input.Roles)
	}

	if len(env.sessions.byID) != 1 {
		t.Fatalf("refresh sessions = %d, want 1", len(env.sessions.byID))
	}
	session := env.sessions.byDigest["refresh-digest"]
	if session == nil || session.AccountID != account.ID {
		t.Fatalf("refresh session = %+v", session)
	}
	if session.FamilyID == uuid.Nil {
		t.Fatal("refresh session family id must be set")
	}
	if !session.ExpiresAt.Equal(env.tokens.refresh.ExpiresAt) {
		t.Fatalf("session expiry = %s, want %s", session.ExpiresAt, env.tokens.refresh.ExpiresAt)
	}
	if len(env.sessions.createdInTx) != 1 || !env.sessions.createdInTx[0] {
		t.Fatalf("session transaction flags = %v", env.sessions.createdInTx)
	}

	if env.uow.calls != 1 {
		t.Fatalf("unit of work calls = %d, want 1", env.uow.calls)
	}
	if len(env.audit.entries) != 1 || !env.audit.inTx[0] {
		t.Fatalf("audit entries/flags = %+v/%v", env.audit.entries, env.audit.inTx)
	}
	entry := env.audit.entries[0]
	if entry.Action != auditActionLogin || entry.ActorID != account.ID.String() ||
		entry.TargetType != "account" || entry.TargetID != account.ID.String() {
		t.Fatalf("login audit = %+v", entry)
	}
	detailJSON, err := json.Marshal(entry.Detail)
	if err != nil {
		t.Fatalf("marshal audit detail: %v", err)
	}
	assertNoPII(t, string(detailJSON), account.Email, "0901234567", "Str0ng-Pass!")
}

func TestLoginRejectsInvalidCredentialsGenerically(t *testing.T) {
	env := newLoginTestEnv(t)
	ctx := context.Background()
	env.seedAccount(t, "guardian@example.com", "Str0ng-Pass!", constants.AccountStatusActive)
	env.seedAccount(t, "google@example.com", "", constants.AccountStatusActive)

	cases := []struct {
		name string
		req  identitydto.LoginRequest
	}{
		{"unknown email", identitydto.LoginRequest{Email: "missing@example.com", Password: "Str0ng-Pass!"}},
		{"malformed email", identitydto.LoginRequest{Email: "not-an-email", Password: "Str0ng-Pass!"}},
		{"wrong password", identitydto.LoginRequest{Email: "guardian@example.com", Password: "Wrong-Pass!"}},
		{"google-only account", identitydto.LoginRequest{Email: "google@example.com", Password: "Str0ng-Pass!"}},
	}

	var firstKey string
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := env.useCase.Login(ctx, tc.req)
			requireAppError(t, err, 401, "")
			var appErr *apperror.Error
			if !errors.As(err, &appErr) {
				t.Fatalf("error type = %T", err)
			}
			if firstKey == "" {
				firstKey = appErr.MessageKey
			} else if appErr.MessageKey != firstKey {
				t.Fatalf("message key = %q, want generic %q", appErr.MessageKey, firstKey)
			}
		})
	}

	if len(env.sessions.byID) != 0 || len(env.audit.entries) != 0 || env.uow.calls != 0 {
		t.Fatal("failed logins must not create a session, audit row or transaction")
	}
	if env.tokens.signCalls != 0 || env.tokens.refreshCalls != 0 {
		t.Fatal("failed logins must not issue tokens")
	}
}

func TestLoginRejectsDisabledAccount(t *testing.T) {
	env := newLoginTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "guardian@example.com", "Str0ng-Pass!", constants.AccountStatusActive)
	account.Status = constants.AccountStatusDisabled
	env.seedGrant(t, account.ID, roleslug.Guardian, nil, nil)

	_, err := env.useCase.Login(ctx, identitydto.LoginRequest{
		Email:    "guardian@example.com",
		Password: "Str0ng-Pass!",
	})
	requireAppError(t, err, 403, "")

	if len(env.sessions.byID) != 0 || len(env.audit.entries) != 0 || env.uow.calls != 0 {
		t.Fatal("disabled login must not create a session, audit row or transaction")
	}
	if env.tokens.signCalls != 0 || env.tokens.refreshCalls != 0 {
		t.Fatal("disabled login must not issue tokens")
	}
}

func TestLoginRequiresAnActiveRole(t *testing.T) {
	env := newLoginTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "guardian@example.com", "Str0ng-Pass!", constants.AccountStatusActive)

	_, err := env.useCase.Login(ctx, identitydto.LoginRequest{
		Email:    "guardian@example.com",
		Password: "Str0ng-Pass!",
	})
	requireAppError(t, err, 403, "")

	revokedAt := time.Now().UTC()
	env.seedGrant(t, account.ID, roleslug.Guardian, nil, &revokedAt)
	_, err = env.useCase.Login(ctx, identitydto.LoginRequest{
		Email:    "guardian@example.com",
		Password: "Str0ng-Pass!",
	})
	requireAppError(t, err, 403, "")

	if len(env.sessions.byID) != 0 || len(env.audit.entries) != 0 || env.uow.calls != 0 {
		t.Fatal("role-less login must not create a session, audit row or transaction")
	}
	if env.tokens.signCalls != 0 || env.tokens.refreshCalls != 0 {
		t.Fatal("role-less login must not issue tokens")
	}
}

func TestLoginDoesNotLockOutRepeatedFailures(t *testing.T) {
	env := newLoginTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "guardian@example.com", "Str0ng-Pass!", constants.AccountStatusActive)
	env.seedGrant(t, account.ID, roleslug.Guardian, nil, nil)

	for attempt := 1; attempt <= 6; attempt++ {
		_, err := env.useCase.Login(ctx, identitydto.LoginRequest{
			Email:    "guardian@example.com",
			Password: "Wrong-Pass!",
		})
		requireAppError(t, err, 401, "")
	}

	result, err := env.useCase.Login(ctx, identitydto.LoginRequest{
		Email:    "guardian@example.com",
		Password: "Str0ng-Pass!",
	})
	if err != nil {
		t.Fatalf("login after repeated failures: %v", err)
	}
	if result.AccessToken == "" || result.RefreshToken == "" {
		t.Fatalf("token response after failures = %+v", result)
	}
	if len(env.sessions.byID) != 1 || len(env.audit.entries) != 1 {
		t.Fatalf("sessions/audit after recovery = %d/%d, want 1/1", len(env.sessions.byID), len(env.audit.entries))
	}
}

// --- Me --------------------------------------------------------------------

type meTestEnv struct {
	useCase  *MeUseCase
	accounts *fakeAccountRepository
	grants   *fakeRoleGrantRepository
	branches *fakeBranchRepository
}

func newMeTestEnv(t *testing.T) *meTestEnv {
	t.Helper()

	env := &meTestEnv{
		accounts: newFakeAccountRepository(),
		grants:   newFakeRoleGrantRepository(),
		branches: newFakeBranchRepository(),
	}
	useCase, err := NewMeUseCase(MeUseCaseDeps{
		Accounts:   env.accounts,
		RoleGrants: env.grants,
		Branches:   env.branches,
	})
	if err != nil {
		t.Fatalf("NewMeUseCase: %v", err)
	}
	env.useCase = useCase
	return env
}

func (env *meTestEnv) seedAccount(t *testing.T, email, displayName, phone string) *entities.Account {
	t.Helper()

	account, err := entities.NewAccount(normalizeEmail(email), displayName, nil, testStringPtr(phone))
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	env.accounts.put(account)
	return account
}

func (env *meTestEnv) seedGrant(t *testing.T, accountID uuid.UUID, role roleslug.RoleSlug, branchID *uuid.UUID, revokedAt *time.Time) *entities.RoleGrant {
	t.Helper()

	grant, err := entities.NewRoleGrant(accountID, role, branchID, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	grant.RevokedAt = revokedAt
	env.grants.grants = append(env.grants.grants, grant)
	return grant
}

func TestGetProfileReturnsActiveRolesAndBranchNames(t *testing.T) {
	env := newMeTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "Guardian@Example.com", "Guardian One", "0901234567")

	branch, err := entities.NewBranch("BR-A", "Branch A", nil, nil, nil)
	if err != nil {
		t.Fatalf("NewBranch: %v", err)
	}
	env.branches.put(branch)

	env.seedGrant(t, account.ID, roleslug.Guardian, nil, nil)
	env.seedGrant(t, account.ID, roleslug.Staff, testUUIDPtr(branch.ID), nil)
	revokedAt := time.Now().UTC()
	env.seedGrant(t, account.ID, roleslug.Manager, testUUIDPtr(branch.ID), &revokedAt)

	profile, err := env.useCase.GetProfile(ctx, account.ID)
	if err != nil {
		t.Fatalf("GetProfile: %v", err)
	}

	if profile.ID != account.ID || profile.Email != "guardian@example.com" || profile.DisplayName != "Guardian One" {
		t.Fatalf("profile = %+v", profile)
	}
	if profile.Phone == nil || *profile.Phone != "0901234567" {
		t.Fatalf("profile phone = %v", profile.Phone)
	}
	if profile.Status != constants.AccountStatusActive {
		t.Fatalf("profile status = %q", profile.Status)
	}
	if profile.CreatedAt.IsZero() || profile.UpdatedAt.IsZero() {
		t.Fatalf("profile timestamps = %s/%s", profile.CreatedAt, profile.UpdatedAt)
	}
	if len(profile.Roles) != 2 {
		t.Fatalf("roles = %+v, want guardian + staff only", profile.Roles)
	}

	var sawGuardian, sawStaff bool
	for _, role := range profile.Roles {
		switch role.Role {
		case roleslug.Guardian:
			sawGuardian = true
			if role.BranchID != nil || role.BranchName != nil {
				t.Fatalf("guardian role = %+v", role)
			}
		case roleslug.Staff:
			sawStaff = true
			if role.BranchID == nil || *role.BranchID != branch.ID {
				t.Fatalf("staff branch id = %v", role.BranchID)
			}
			if role.BranchName == nil || *role.BranchName != "Branch A" {
				t.Fatalf("staff branch name = %v", role.BranchName)
			}
		default:
			t.Fatalf("unexpected role = %+v", role)
		}
	}
	if !sawGuardian || !sawStaff {
		t.Fatalf("roles = %+v, want guardian and staff", profile.Roles)
	}
}

func TestUpdateProfilePatchesMutableFieldsAndKeepsEmail(t *testing.T) {
	env := newMeTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "guardian@example.com", "Old Name", "0901234567")
	env.seedGrant(t, account.ID, roleslug.Guardian, nil, nil)

	profile, err := env.useCase.UpdateProfile(ctx, account.ID, identitydto.UpdateProfileRequest{
		DisplayName: testStringPtr("  New Name  "),
	})
	if err != nil {
		t.Fatalf("UpdateProfile displayName: %v", err)
	}
	if profile.DisplayName != "New Name" || profile.Email != "guardian@example.com" {
		t.Fatalf("updated profile = %+v", profile)
	}
	if profile.Phone == nil || *profile.Phone != "0901234567" {
		t.Fatalf("phone after displayName patch = %v", profile.Phone)
	}
	if len(profile.Roles) != 1 || profile.Roles[0].Role != roleslug.Guardian {
		t.Fatalf("roles after update = %+v", profile.Roles)
	}

	profile, err = env.useCase.UpdateProfile(ctx, account.ID, identitydto.UpdateProfileRequest{
		Phone: testStringPtr(" +84901234567 "),
	})
	if err != nil {
		t.Fatalf("UpdateProfile phone: %v", err)
	}
	if profile.DisplayName != "New Name" {
		t.Fatalf("displayName after phone patch = %q", profile.DisplayName)
	}
	if profile.Phone == nil || *profile.Phone != "+84901234567" {
		t.Fatalf("phone = %v", profile.Phone)
	}
	if profile.Email != "guardian@example.com" {
		t.Fatalf("email changed to %q", profile.Email)
	}
	if account.Email != "guardian@example.com" {
		t.Fatalf("stored email changed to %q", account.Email)
	}
}

func TestUpdateProfileValidatesDisplayNameAndPhone(t *testing.T) {
	env := newMeTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "guardian@example.com", "Old Name", "0901234567")

	cases := []struct {
		name string
		req  identitydto.UpdateProfileRequest
	}{
		{"no fields", identitydto.UpdateProfileRequest{}},
		{"displayName blank", identitydto.UpdateProfileRequest{DisplayName: testStringPtr("   ")}},
		{"displayName too short", identitydto.UpdateProfileRequest{DisplayName: testStringPtr(" A ")}},
		{"displayName too long", identitydto.UpdateProfileRequest{DisplayName: testStringPtr(strings.Repeat("a", 101))}},
		{"phone too short", identitydto.UpdateProfileRequest{Phone: testStringPtr("12345678")}},
		{"phone too long", identitydto.UpdateProfileRequest{Phone: testStringPtr("1234567890123456")}},
		{"phone non numeric", identitydto.UpdateProfileRequest{Phone: testStringPtr("+12a4567890")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := env.useCase.UpdateProfile(ctx, account.ID, tc.req)
			requireAppError(t, err, 400, "")
		})
	}

	if account.DisplayName != "Old Name" || account.Phone == nil || *account.Phone != "0901234567" {
		t.Fatalf("invalid patches mutated the account: %+v", account)
	}

	profile, err := env.useCase.UpdateProfile(ctx, account.ID, identitydto.UpdateProfileRequest{
		Phone: testStringPtr(""),
	})
	if err != nil {
		t.Fatalf("UpdateProfile clear phone: %v", err)
	}
	if profile.Phone != nil {
		t.Fatalf("empty phone must clear the value, got %v", profile.Phone)
	}

	profile, err = env.useCase.UpdateProfile(ctx, account.ID, identitydto.UpdateProfileRequest{
		DisplayName: testStringPtr("AB"),
		Phone:       testStringPtr("+123456789"),
	})
	if err != nil {
		t.Fatalf("UpdateProfile minimum valid values: %v", err)
	}
	if profile.DisplayName != "AB" || profile.Phone == nil || *profile.Phone != "+123456789" {
		t.Fatalf("minimum valid profile = %+v", profile)
	}

	profile, err = env.useCase.UpdateProfile(ctx, account.ID, identitydto.UpdateProfileRequest{
		Phone: testStringPtr("123456789012345"),
	})
	if err != nil {
		t.Fatalf("UpdateProfile maximum phone length: %v", err)
	}
	if profile.Phone == nil || *profile.Phone != "123456789012345" {
		t.Fatalf("15-digit phone = %v", profile.Phone)
	}
}

func TestMeRejectsUnknownAccount(t *testing.T) {
	env := newMeTestEnv(t)
	ctx := context.Background()

	_, err := env.useCase.GetProfile(ctx, uuid.New())
	requireAppError(t, err, 401, "")

	_, err = env.useCase.UpdateProfile(ctx, uuid.New(), identitydto.UpdateProfileRequest{
		DisplayName: testStringPtr("Valid Name"),
	})
	requireAppError(t, err, 401, "")
}

type googleTestEnv struct {
	useCase       *GoogleUseCase
	clock         *testClock
	accounts      *fakeAccountRepository
	identities    *fakeAccountIdentityRepository
	grants        *fakeRoleGrantRepository
	sessions      *fakeRefreshSessionRepository
	registrations *fakeRegistrationStore
	otp           *fakeOTPStore
	outbox        *fakeOutboxRepository
	tokens        *fakeTokenService
	audit         *fakeAuditRecorder
	uow           *fakeUnitOfWork
	oauth         *fakeOAuthProvider
	otpGen        *fakeOTPGenerator
}

func newGoogleTestEnv(t *testing.T, codes ...string) *googleTestEnv {
	t.Helper()

	clock := newTestClock()
	uow := &fakeUnitOfWork{}
	policy := ports.OTPPolicy{
		Length:         6,
		TTL:            15 * time.Minute,
		ResendCooldown: time.Minute,
		MaxAttempts:    5,
	}
	env := &googleTestEnv{
		clock:         clock,
		accounts:      newFakeAccountRepository(),
		identities:    newFakeAccountIdentityRepository(),
		grants:        newFakeRoleGrantRepository(),
		sessions:      newFakeRefreshSessionRepository(uow),
		registrations: newFakeRegistrationStore(),
		otp:           newFakeOTPStore(clock, policy),
		uow:           uow,
		tokens:        newFakeTokenService(),
		otpGen:        newFakeOTPGenerator(codes...),
		oauth:         &fakeOAuthProvider{},
	}
	env.outbox = newFakeOutboxRepository(uow)
	env.audit = newFakeAuditRecorder(uow)

	useCase, err := NewGoogleUseCase(GoogleUseCaseDeps{
		UnitOfWork:      uow,
		Accounts:        env.accounts,
		Identities:      env.identities,
		RoleGrants:      env.grants,
		RefreshSessions: env.sessions,
		Registrations:   env.registrations,
		OTP:             env.otp,
		OTPGenerator:    env.otpGen,
		Tokens:          env.tokens,
		OAuth:           env.oauth,
		Outbox:          env.outbox,
		Audit:           env.audit,
		RedirectURIs:    []string{"http://localhost:3000"},
		OTPPolicy:       policy,
		Producer:        "commerce",
		Now:             clock.Now,
	})
	if err != nil {
		t.Fatalf("NewGoogleUseCase: %v", err)
	}
	env.useCase = useCase
	return env
}

func (env *googleTestEnv) seedAccount(t *testing.T, email string, withPassword bool, status constants.AccountStatus) *entities.Account {
	t.Helper()

	var passwordHash *string
	if withPassword {
		hash, err := fakePasswordHasher{}.Hash("Str0ng-Pass!")
		if err != nil {
			t.Fatalf("hash password: %v", err)
		}
		passwordHash = &hash
	}
	account, err := entities.NewAccount(normalizeEmail(email), "Guardian One", passwordHash, nil)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	account.Status = status
	env.accounts.put(account)
	return account
}

func (env *googleTestEnv) seedGuardianGrant(t *testing.T, accountID uuid.UUID) *entities.RoleGrant {
	t.Helper()

	grant, err := entities.NewRoleGrant(accountID, roleslug.Guardian, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	env.grants.grants = append(env.grants.grants, grant)
	return grant
}

func (env *googleTestEnv) seedIdentity(t *testing.T, accountID uuid.UUID, providerUserID string) *entities.AccountIdentity {
	t.Helper()

	identity, err := entities.NewAccountIdentity(accountID, constants.IdentityProviderGoogle, providerUserID)
	if err != nil {
		t.Fatalf("NewAccountIdentity: %v", err)
	}
	if err := env.identities.Create(context.Background(), identity); err != nil {
		t.Fatalf("create identity: %v", err)
	}
	return identity
}

func TestGoogleExchangeCreatesGuardianAndCancelsPendingRegistration(t *testing.T) {
	env := newGoogleTestEnv(t)
	ctx := context.Background()
	env.oauth.identity = ports.OAuthIdentity{
		ProviderUserID: "google-new",
		Email:          "New.User@Example.com",
		Name:           "  New User  ",
	}
	pending := ports.RegistrationData{
		RegistrationID:    uuid.New(),
		Email:             "new.user@example.com",
		PasswordHash:      "pending-hash",
		DisplayName:       "Pending Name",
		Phone:             "0901234567",
		CreatedAt:         env.clock.Now(),
		OTPExpiresAt:      env.clock.Now().Add(15 * time.Minute),
		ResendAvailableAt: env.clock.Now().Add(time.Minute),
	}
	if err := env.registrations.Save(ctx, pending); err != nil {
		t.Fatalf("save pending registration: %v", err)
	}
	if err := env.otp.Issue(ctx, ports.OTPPurposeRegistration, pending.RegistrationID, "111111"); err != nil {
		t.Fatalf("issue registration otp: %v", err)
	}

	token, err := env.useCase.Exchange(ctx, identitydto.GoogleExchangeRequest{
		Code:        "auth-code",
		RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier,
	})
	if err != nil {
		t.Fatalf("Exchange: %v", err)
	}
	if env.oauth.calls != 1 || env.oauth.lastCode != "auth-code" {
		t.Fatalf("oauth calls = %d, last code = %q", env.oauth.calls, env.oauth.lastCode)
	}
	if env.oauth.lastRedirectURI != "http://localhost:3000" || env.oauth.lastCodeVerifier != testCodeVerifier {
		t.Fatalf("oauth redirect/verifier = %q/%q", env.oauth.lastRedirectURI, env.oauth.lastCodeVerifier)
	}
	if token.AccessToken == "" || token.RefreshToken == "" || token.TokenType != "Bearer" {
		t.Fatalf("token response = %+v", token)
	}

	account, err := env.accounts.GetByEmail(ctx, "new.user@example.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if token.Account.ID != account.ID {
		t.Fatalf("token account = %s, want %s", token.Account.ID, account.ID)
	}
	if account.Status != constants.AccountStatusActive || account.PasswordHash != nil {
		t.Fatalf("account = %+v", account)
	}
	if account.DisplayName != "New User" {
		t.Fatalf("displayName = %q, want New User", account.DisplayName)
	}
	grants, err := env.grants.ListActiveByAccount(ctx, account.ID)
	if err != nil || len(grants) != 1 || grants[0].RoleSlug != roleslug.Guardian {
		t.Fatalf("grants = %+v/%v", grants, err)
	}
	link, err := env.identities.GetByProviderUserID(ctx, constants.IdentityProviderGoogle, "google-new")
	if err != nil || link.AccountID != account.ID {
		t.Fatalf("google link = %+v/%v", link, err)
	}
	if _, err := env.registrations.GetByEmail(ctx, "new.user@example.com"); !errors.Is(err, ports.ErrRegistrationNotFound) {
		t.Fatalf("pending registration must be deleted, got %v", err)
	}
	if _, err := env.otp.GetCode(ctx, ports.OTPPurposeRegistration, pending.RegistrationID); !errors.Is(err, ports.ErrOTPNotFound) {
		t.Fatalf("pending otp must be cleared, got %v", err)
	}
	if len(env.sessions.byID) != 1 || !env.sessions.createdInTx[0] {
		t.Fatalf("sessions = %d, inTx = %v", len(env.sessions.byID), env.sessions.createdInTx)
	}
	if len(env.audit.entries) != 1 || env.audit.entries[0].Action != auditActionLogin {
		t.Fatalf("audit = %+v", env.audit.entries)
	}
	if got := env.audit.entries[0].Detail["method"]; got != googleProviderName {
		t.Fatalf("audit method = %v, want %s", got, googleProviderName)
	}
}

func TestGoogleExchangeRejectsPasswordAccountWithConflict(t *testing.T) {
	env := newGoogleTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "guardian@example.com", true, constants.AccountStatusActive)
	env.seedGuardianGrant(t, account.ID)
	env.oauth.identity = ports.OAuthIdentity{
		ProviderUserID: "google-conflict",
		Email:          account.Email,
		Name:           "Guardian One",
	}

	_, err := env.useCase.Exchange(ctx, identitydto.GoogleExchangeRequest{
		Code:        "auth-code",
		RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier,
	})
	requireAppError(t, err, 409, identityerrors.CodeGoogleConflict)
	if len(env.identities.byID) != 0 {
		t.Fatal("a password conflict must not create a Google link")
	}
}

func TestGoogleExchangeLogsInLinkedAccount(t *testing.T) {
	env := newGoogleTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "linked@example.com", false, constants.AccountStatusActive)
	env.seedGuardianGrant(t, account.ID)
	env.seedIdentity(t, account.ID, "google-linked")
	env.oauth.identity = ports.OAuthIdentity{
		ProviderUserID: "google-linked",
		Email:          "changed@example.com",
		Name:           "Changed Email",
	}

	token, err := env.useCase.Exchange(ctx, identitydto.GoogleExchangeRequest{
		Code:        "auth-code",
		RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier,
	})
	if err != nil {
		t.Fatalf("Exchange: %v", err)
	}
	if token.Account.ID != account.ID {
		t.Fatalf("token account = %s, want %s", token.Account.ID, account.ID)
	}
	if len(env.accounts.byID) != 1 || len(env.identities.byID) != 1 {
		t.Fatalf("accounts = %d, identities = %d, want 1/1", len(env.accounts.byID), len(env.identities.byID))
	}
}

func TestGoogleLinkAttachesIdentityAndAudits(t *testing.T) {
	env := newGoogleTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "link@example.com", true, constants.AccountStatusActive)
	env.seedGuardianGrant(t, account.ID)
	env.oauth.identity = ports.OAuthIdentity{
		ProviderUserID: "google-link",
		Email:          account.Email,
		Name:           "Guardian One",
	}

	profile, err := env.useCase.Link(ctx, account.ID, identitydto.GoogleExchangeRequest{
		Code:        "auth-code",
		RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier,
	})
	if err != nil {
		t.Fatalf("Link: %v", err)
	}
	if profile.ID != account.ID {
		t.Fatalf("profile id = %s, want %s", profile.ID, account.ID)
	}
	link, err := env.identities.GetByProviderUserID(ctx, constants.IdentityProviderGoogle, "google-link")
	if err != nil || link.AccountID != account.ID {
		t.Fatalf("google link = %+v/%v", link, err)
	}
	if len(env.audit.entries) != 1 || env.audit.entries[0].Action != auditActionGoogleLink {
		t.Fatalf("audit = %+v", env.audit.entries)
	}
}

func TestGoogleLinkRejectsForeignIdentityOrEmail(t *testing.T) {
	t.Run("provider identity already owned", func(t *testing.T) {
		env := newGoogleTestEnv(t)
		ctx := context.Background()
		owner := env.seedAccount(t, "owner@example.com", false, constants.AccountStatusActive)
		env.seedIdentity(t, owner.ID, "google-owned")
		account := env.seedAccount(t, "link@example.com", true, constants.AccountStatusActive)
		env.oauth.identity = ports.OAuthIdentity{
			ProviderUserID: "google-owned",
			Email:          account.Email,
			Name:           "Guardian One",
		}

		_, err := env.useCase.Link(ctx, account.ID, identitydto.GoogleExchangeRequest{
			Code:        "auth-code",
			RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier,
		})
		requireAppError(t, err, 409, identityerrors.CodeGoogleConflict)
	})

	t.Run("different verified email", func(t *testing.T) {
		env := newGoogleTestEnv(t)
		ctx := context.Background()
		account := env.seedAccount(t, "link@example.com", true, constants.AccountStatusActive)
		env.oauth.identity = ports.OAuthIdentity{
			ProviderUserID: "google-other-email",
			Email:          "someone-else@example.com",
			Name:           "Someone Else",
		}

		_, err := env.useCase.Link(ctx, account.ID, identitydto.GoogleExchangeRequest{
			Code:        "auth-code",
			RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier,
		})
		requireAppError(t, err, 409, identityerrors.CodeGoogleConflict)
	})
}

func TestGoogleUnlinkRequestWritesOTPEvent(t *testing.T) {
	env := newGoogleTestEnv(t, "654321")
	ctx := context.Background()
	account := env.seedAccount(t, "unlink@example.com", true, constants.AccountStatusActive)
	env.seedGuardianGrant(t, account.ID)
	env.seedIdentity(t, account.ID, "google-unlink")

	if err := env.useCase.RequestUnlink(ctx, account.ID); err != nil {
		t.Fatalf("RequestUnlink: %v", err)
	}
	code, err := env.otp.GetCode(ctx, ports.OTPPurposeGoogleUnlink, account.ID)
	if err != nil || code != "654321" {
		t.Fatalf("unlink otp = %q/%v", code, err)
	}
	if len(env.outbox.records) != 1 {
		t.Fatalf("outbox records = %d, want 1", len(env.outbox.records))
	}
	record := env.outbox.records[0]
	if record.Topic != eventTypeGoogleUnlinkOTPRequested {
		t.Fatalf("topic = %q", record.Topic)
	}
	if len(env.outbox.createdInTx) != 1 || !env.outbox.createdInTx[0] {
		t.Fatalf("outbox in transaction = %v", env.outbox.createdInTx)
	}
	envelope := decodeEvent(t, []byte(record.Payload))
	if envelope["eventType"] != eventTypeGoogleUnlinkOTPRequested {
		t.Fatalf("eventType = %v", envelope["eventType"])
	}
	payload, ok := envelope["payload"].(map[string]any)
	if !ok {
		t.Fatalf("payload = %T", envelope["payload"])
	}
	if payload["otp"] != "654321" || payload["accountId"] != account.ID.String() {
		t.Fatalf("payload = %+v", payload)
	}
	assertNoPII(t, string(record.Payload), account.Email, "Str0ng-Pass!")
	if len(env.audit.entries) != 1 || env.audit.entries[0].Action != auditActionGoogleUnlinkRequest {
		t.Fatalf("audit = %+v", env.audit.entries)
	}

	if err := env.useCase.RequestUnlink(ctx, account.ID); err == nil {
		t.Fatal("a second unlink request inside the cooldown must be rejected")
	} else {
		requireAppError(t, err, 429, "")
	}
}

func TestGoogleUnlinkRequestRejectsGoogleOnlyAccount(t *testing.T) {
	env := newGoogleTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "google-only@example.com", false, constants.AccountStatusActive)
	env.seedIdentity(t, account.ID, "google-only")

	err := env.useCase.RequestUnlink(ctx, account.ID)
	requireAppError(t, err, 409, identityerrors.CodeGoogleUnlinkRequiresPassword)
	if len(env.outbox.records) != 0 {
		t.Fatal("a Google-only account must not receive an unlink OTP")
	}
}

func TestGoogleConfirmUnlinkVerifiesOTPAndAudits(t *testing.T) {
	env := newGoogleTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "confirm-unlink@example.com", true, constants.AccountStatusActive)
	env.seedGuardianGrant(t, account.ID)
	env.seedIdentity(t, account.ID, "google-confirm")
	if err := env.otp.Issue(ctx, ports.OTPPurposeGoogleUnlink, account.ID, "654321"); err != nil {
		t.Fatalf("issue unlink otp: %v", err)
	}

	err := env.useCase.ConfirmUnlink(ctx, account.ID, identitydto.GoogleUnlinkConfirmRequest{OTPCode: "000000"})
	requireAppError(t, err, 400, identityerrors.CodeOTPInvalid)
	if _, err := env.identities.GetByProviderUserID(ctx, constants.IdentityProviderGoogle, "google-confirm"); err != nil {
		t.Fatalf("a wrong OTP must keep the Google link: %v", err)
	}

	if err := env.useCase.ConfirmUnlink(ctx, account.ID, identitydto.GoogleUnlinkConfirmRequest{OTPCode: "654321"}); err != nil {
		t.Fatalf("ConfirmUnlink: %v", err)
	}
	if _, err := env.identities.GetByProviderUserID(ctx, constants.IdentityProviderGoogle, "google-confirm"); !errors.Is(err, errFakeNotFound) {
		t.Fatalf("google link must be removed, got %v", err)
	}
	if len(env.audit.entries) != 1 || env.audit.entries[0].Action != auditActionGoogleUnlinkConfirm {
		t.Fatalf("audit = %+v", env.audit.entries)
	}
}

func TestGoogleExchangeRejectsInvalidRequests(t *testing.T) {
	cases := []struct {
		name     string
		redirect string
		code     string
		verifier string
		identity ports.OAuthIdentity
		oauthErr error
		wantCode int
	}{
		{name: "redirect not allowed", redirect: "http://evil.example", code: "code", verifier: testCodeVerifier, wantCode: 400},
		{name: "empty code", redirect: "http://localhost:3000", verifier: testCodeVerifier, wantCode: 400},
		{name: "missing verifier", redirect: "http://localhost:3000", code: "code", wantCode: 400},
		{name: "short verifier", redirect: "http://localhost:3000", code: "code", verifier: "short", wantCode: 400},
		{name: "provider error", redirect: "http://localhost:3000", code: "code", verifier: testCodeVerifier, oauthErr: errors.New("google down"), wantCode: 503},
		{name: "missing email", redirect: "http://localhost:3000", code: "code", verifier: testCodeVerifier, identity: ports.OAuthIdentity{ProviderUserID: "id"}, wantCode: 400},
		{name: "missing provider id", redirect: "http://localhost:3000", code: "code", verifier: testCodeVerifier, identity: ports.OAuthIdentity{Email: "a@example.com"}, wantCode: 400},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newGoogleTestEnv(t)
			env.oauth.identity = tc.identity
			env.oauth.err = tc.oauthErr
			_, err := env.useCase.Exchange(context.Background(), identitydto.GoogleExchangeRequest{
				Code:         tc.code,
				RedirectURI:  tc.redirect,
				CodeVerifier: tc.verifier,
			})
			requireAppError(t, err, tc.wantCode, "")
		})
	}
}

func TestGoogleExchangeRejectsDisabledLinkedAccount(t *testing.T) {
	env := newGoogleTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "disabled@example.com", false, constants.AccountStatusDisabled)
	env.seedIdentity(t, account.ID, "google-disabled")
	env.oauth.identity = ports.OAuthIdentity{ProviderUserID: "google-disabled", Email: account.Email}

	_, err := env.useCase.Exchange(ctx, identitydto.GoogleExchangeRequest{Code: "code", RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier})
	requireAppError(t, err, 403, "")
}

func TestGoogleExchangeLinkedAccountWithoutGrantsIsForbidden(t *testing.T) {
	env := newGoogleTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "no-grant@example.com", false, constants.AccountStatusActive)
	env.seedIdentity(t, account.ID, "google-no-grant")
	env.oauth.identity = ports.OAuthIdentity{ProviderUserID: "google-no-grant", Email: account.Email}

	_, err := env.useCase.Exchange(ctx, identitydto.GoogleExchangeRequest{Code: "code", RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier})
	requireAppError(t, err, 403, "")
}

func TestGoogleExchangeDisabledEmailAccountIsForbidden(t *testing.T) {
	env := newGoogleTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "disabled-email@example.com", false, constants.AccountStatusDisabled)
	env.seedGuardianGrant(t, account.ID)
	env.oauth.identity = ports.OAuthIdentity{ProviderUserID: "google-email", Email: account.Email}

	_, err := env.useCase.Exchange(ctx, identitydto.GoogleExchangeRequest{Code: "code", RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier})
	requireAppError(t, err, 403, "")
}

func TestGoogleLinkRejectsMissingOrInactiveAccount(t *testing.T) {
	t.Run("missing account", func(t *testing.T) {
		env := newGoogleTestEnv(t)
		env.oauth.identity = ports.OAuthIdentity{ProviderUserID: "google-link", Email: "link@example.com"}
		_, err := env.useCase.Link(context.Background(), uuid.New(), identitydto.GoogleExchangeRequest{Code: "code", RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier})
		requireAppError(t, err, 401, "")
	})

	t.Run("google-only account", func(t *testing.T) {
		env := newGoogleTestEnv(t)
		account := env.seedAccount(t, "google-only@example.com", false, constants.AccountStatusActive)
		env.oauth.identity = ports.OAuthIdentity{ProviderUserID: "google-link", Email: account.Email}
		_, err := env.useCase.Link(context.Background(), account.ID, identitydto.GoogleExchangeRequest{Code: "code", RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier})
		requireAppError(t, err, 409, identityerrors.CodeGoogleConflict)
	})

	t.Run("disabled account", func(t *testing.T) {
		env := newGoogleTestEnv(t)
		account := env.seedAccount(t, "disabled-link@example.com", true, constants.AccountStatusDisabled)
		env.oauth.identity = ports.OAuthIdentity{ProviderUserID: "google-link", Email: account.Email}
		_, err := env.useCase.Link(context.Background(), account.ID, identitydto.GoogleExchangeRequest{Code: "code", RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier})
		requireAppError(t, err, 403, "")
	})
}

func TestGoogleLinkRejectsAlreadyLinkedAccount(t *testing.T) {
	env := newGoogleTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "linked-again@example.com", true, constants.AccountStatusActive)
	env.seedIdentity(t, account.ID, "google-existing")
	env.oauth.identity = ports.OAuthIdentity{ProviderUserID: "google-new-link", Email: account.Email}

	_, err := env.useCase.Link(ctx, account.ID, identitydto.GoogleExchangeRequest{Code: "code", RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier})
	requireAppError(t, err, 409, identityerrors.CodeGoogleConflict)
}

func TestGoogleUnlinkRejectsMissingOrUnlinkedAccount(t *testing.T) {
	t.Run("missing account", func(t *testing.T) {
		env := newGoogleTestEnv(t)
		err := env.useCase.RequestUnlink(context.Background(), uuid.New())
		requireAppError(t, err, 401, "")
	})

	t.Run("no google link", func(t *testing.T) {
		env := newGoogleTestEnv(t)
		account := env.seedAccount(t, "no-link@example.com", true, constants.AccountStatusActive)
		err := env.useCase.RequestUnlink(context.Background(), account.ID)
		requireAppError(t, err, 409, identityerrors.CodeGoogleConflict)
	})
}

func TestGoogleConfirmUnlinkHandlesMissingLinkAndMaxAttempts(t *testing.T) {
	t.Run("missing link is a no-op", func(t *testing.T) {
		env := newGoogleTestEnv(t)
		ctx := context.Background()
		account := env.seedAccount(t, "missing-link@example.com", true, constants.AccountStatusActive)
		if err := env.otp.Issue(ctx, ports.OTPPurposeGoogleUnlink, account.ID, "654321"); err != nil {
			t.Fatalf("issue unlink otp: %v", err)
		}
		if err := env.useCase.ConfirmUnlink(ctx, account.ID, identitydto.GoogleUnlinkConfirmRequest{OTPCode: "654321"}); err != nil {
			t.Fatalf("ConfirmUnlink without a link: %v", err)
		}
		if len(env.audit.entries) != 0 {
			t.Fatalf("audit = %+v", env.audit.entries)
		}
	})

	t.Run("max attempts clear the otp", func(t *testing.T) {
		env := newGoogleTestEnv(t)
		ctx := context.Background()
		account := env.seedAccount(t, "max-attempts@example.com", true, constants.AccountStatusActive)
		env.seedIdentity(t, account.ID, "google-max-attempts")
		if err := env.otp.Issue(ctx, ports.OTPPurposeGoogleUnlink, account.ID, "654321"); err != nil {
			t.Fatalf("issue unlink otp: %v", err)
		}
		for range 5 {
			err := env.useCase.ConfirmUnlink(ctx, account.ID, identitydto.GoogleUnlinkConfirmRequest{OTPCode: "000000"})
			requireAppError(t, err, 400, identityerrors.CodeOTPInvalid)
		}
		if _, err := env.otp.GetCode(ctx, ports.OTPPurposeGoogleUnlink, account.ID); !errors.Is(err, ports.ErrOTPNotFound) {
			t.Fatalf("otp must be cleared after max attempts, got %v", err)
		}
	})
}

func TestGoogleExchangeAttachesIdentityToPasswordlessAccount(t *testing.T) {
	env := newGoogleTestEnv(t)
	ctx := context.Background()
	account := env.seedAccount(t, "attach@example.com", false, constants.AccountStatusActive)
	env.seedGuardianGrant(t, account.ID)
	env.oauth.identity = ports.OAuthIdentity{ProviderUserID: "google-attach", Email: account.Email}

	token, err := env.useCase.Exchange(ctx, identitydto.GoogleExchangeRequest{Code: "code", RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier})
	if err != nil {
		t.Fatalf("Exchange: %v", err)
	}
	if token.Account.ID != account.ID {
		t.Fatalf("token account = %s, want %s", token.Account.ID, account.ID)
	}
	link, err := env.identities.GetByProviderUserID(ctx, constants.IdentityProviderGoogle, "google-attach")
	if err != nil || link.AccountID != account.ID {
		t.Fatalf("google link = %+v/%v", link, err)
	}
}

func TestGoogleDisplayName(t *testing.T) {
	cases := []struct {
		name  string
		email string
		want  string
	}{
		{name: "Real Name", email: "ignored@example.com", want: "Real Name"},
		{name: "", email: "abc@example.com", want: "abc"},
		{name: " A ", email: "abc@example.com", want: "Guardian"},
		{name: strings.Repeat("x", 120), email: "abc@example.com", want: strings.Repeat("x", 100)},
	}
	for _, tc := range cases {
		if got := googleDisplayName(tc.name, tc.email); got != tc.want {
			t.Fatalf("googleDisplayName(%q, %q) = %q, want %q", tc.name, tc.email, got, tc.want)
		}
	}
}

func TestGoogleUseCaseRejectsMissingDeps(t *testing.T) {
	base := func() GoogleUseCaseDeps {
		return GoogleUseCaseDeps{
			UnitOfWork:      &fakeUnitOfWork{},
			Accounts:        newFakeAccountRepository(),
			Identities:      newFakeAccountIdentityRepository(),
			RoleGrants:      newFakeRoleGrantRepository(),
			RefreshSessions: newFakeRefreshSessionRepository(),
			Registrations:   newFakeRegistrationStore(),
			OTP:             newFakeOTPStore(newTestClock(), ports.OTPPolicy{}),
			OTPGenerator:    newFakeOTPGenerator(),
			Tokens:          newFakeTokenService(),
			OAuth:           &fakeOAuthProvider{},
			Outbox:          newFakeOutboxRepository(nil),
			Audit:           newFakeAuditRecorder(nil),
		}
	}
	cases := map[string]func(*GoogleUseCaseDeps){
		"unit of work":     func(d *GoogleUseCaseDeps) { d.UnitOfWork = nil },
		"accounts":         func(d *GoogleUseCaseDeps) { d.Accounts = nil },
		"identities":       func(d *GoogleUseCaseDeps) { d.Identities = nil },
		"role grants":      func(d *GoogleUseCaseDeps) { d.RoleGrants = nil },
		"refresh sessions": func(d *GoogleUseCaseDeps) { d.RefreshSessions = nil },
		"registrations":    func(d *GoogleUseCaseDeps) { d.Registrations = nil },
		"otp":              func(d *GoogleUseCaseDeps) { d.OTP = nil },
		"otp generator":    func(d *GoogleUseCaseDeps) { d.OTPGenerator = nil },
		"tokens":           func(d *GoogleUseCaseDeps) { d.Tokens = nil },
		"oauth":            func(d *GoogleUseCaseDeps) { d.OAuth = nil },
		"outbox":           func(d *GoogleUseCaseDeps) { d.Outbox = nil },
		"audit":            func(d *GoogleUseCaseDeps) { d.Audit = nil },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			deps := base()
			mutate(&deps)
			if _, err := NewGoogleUseCase(deps); err == nil {
				t.Fatalf("NewGoogleUseCase must reject a missing %s", name)
			}
		})
	}
}

func TestRegisterUseCaseRejectsMissingDeps(t *testing.T) {
	base := func() RegisterUseCaseDeps {
		return RegisterUseCaseDeps{
			UnitOfWork:      &fakeUnitOfWork{},
			Accounts:        newFakeAccountRepository(),
			RoleGrants:      newFakeRoleGrantRepository(),
			RefreshSessions: newFakeRefreshSessionRepository(),
			Registrations:   newFakeRegistrationStore(),
			OTP:             newFakeOTPStore(newTestClock(), ports.OTPPolicy{}),
			Outbox:          newFakeOutboxRepository(nil),
			Passwords:       fakePasswordHasher{},
			OTPGenerator:    newFakeOTPGenerator(),
			Tokens:          newFakeTokenService(),
			Audit:           newFakeAuditRecorder(nil),
		}
	}
	cases := map[string]func(*RegisterUseCaseDeps){
		"unit of work":     func(d *RegisterUseCaseDeps) { d.UnitOfWork = nil },
		"accounts":         func(d *RegisterUseCaseDeps) { d.Accounts = nil },
		"role grants":      func(d *RegisterUseCaseDeps) { d.RoleGrants = nil },
		"refresh sessions": func(d *RegisterUseCaseDeps) { d.RefreshSessions = nil },
		"registrations":    func(d *RegisterUseCaseDeps) { d.Registrations = nil },
		"otp":              func(d *RegisterUseCaseDeps) { d.OTP = nil },
		"outbox":           func(d *RegisterUseCaseDeps) { d.Outbox = nil },
		"passwords":        func(d *RegisterUseCaseDeps) { d.Passwords = nil },
		"otp generator":    func(d *RegisterUseCaseDeps) { d.OTPGenerator = nil },
		"tokens":           func(d *RegisterUseCaseDeps) { d.Tokens = nil },
		"audit":            func(d *RegisterUseCaseDeps) { d.Audit = nil },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			deps := base()
			mutate(&deps)
			if _, err := NewRegisterUseCase(deps); err == nil {
				t.Fatalf("NewRegisterUseCase must reject a missing %s", name)
			}
		})
	}
}

func TestLoginUseCaseRejectsMissingDeps(t *testing.T) {
	base := func() LoginUseCaseDeps {
		return LoginUseCaseDeps{
			UnitOfWork:      &fakeUnitOfWork{},
			Accounts:        newFakeAccountRepository(),
			RoleGrants:      newFakeRoleGrantRepository(),
			RefreshSessions: newFakeRefreshSessionRepository(),
			Passwords:       fakePasswordHasher{},
			Tokens:          newFakeTokenService(),
			Audit:           newFakeAuditRecorder(nil),
		}
	}
	cases := map[string]func(*LoginUseCaseDeps){
		"unit of work":     func(d *LoginUseCaseDeps) { d.UnitOfWork = nil },
		"accounts":         func(d *LoginUseCaseDeps) { d.Accounts = nil },
		"role grants":      func(d *LoginUseCaseDeps) { d.RoleGrants = nil },
		"refresh sessions": func(d *LoginUseCaseDeps) { d.RefreshSessions = nil },
		"passwords":        func(d *LoginUseCaseDeps) { d.Passwords = nil },
		"tokens":           func(d *LoginUseCaseDeps) { d.Tokens = nil },
		"audit":            func(d *LoginUseCaseDeps) { d.Audit = nil },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			deps := base()
			mutate(&deps)
			if _, err := NewLoginUseCase(deps); err == nil {
				t.Fatalf("NewLoginUseCase must reject a missing %s", name)
			}
		})
	}
}

func TestMeUseCaseRejectsMissingDeps(t *testing.T) {
	base := func() MeUseCaseDeps {
		return MeUseCaseDeps{
			Accounts:   newFakeAccountRepository(),
			RoleGrants: newFakeRoleGrantRepository(),
			Branches:   newFakeBranchRepository(),
		}
	}
	cases := map[string]func(*MeUseCaseDeps){
		"accounts":    func(d *MeUseCaseDeps) { d.Accounts = nil },
		"role grants": func(d *MeUseCaseDeps) { d.RoleGrants = nil },
		"branches":    func(d *MeUseCaseDeps) { d.Branches = nil },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			deps := base()
			mutate(&deps)
			if _, err := NewMeUseCase(deps); err == nil {
				t.Fatalf("NewMeUseCase must reject a missing %s", name)
			}
		})
	}
}

func TestLoginFailurePaths(t *testing.T) {
	t.Run("no active grant", func(t *testing.T) {
		env := newLoginTestEnv(t)
		ctx := context.Background()
		env.seedAccount(t, "no-grant@example.com", "Str0ng-Pass!", constants.AccountStatusActive)
		_, err := env.useCase.Login(ctx, identitydto.LoginRequest{Email: "no-grant@example.com", Password: "Str0ng-Pass!"})
		requireAppError(t, err, 403, "")
	})

	t.Run("refresh token error", func(t *testing.T) {
		env := newLoginTestEnv(t)
		ctx := context.Background()
		account := env.seedAccount(t, "refresh-error@example.com", "Str0ng-Pass!", constants.AccountStatusActive)
		env.seedGrant(t, account.ID, roleslug.Guardian, nil, nil)
		env.tokens.refreshErr = errors.New("token service down")
		_, err := env.useCase.Login(ctx, identitydto.LoginRequest{Email: "refresh-error@example.com", Password: "Str0ng-Pass!"})
		if err == nil {
			t.Fatal("a refresh-token failure must be returned")
		}
	})

	t.Run("access token error", func(t *testing.T) {
		env := newLoginTestEnv(t)
		ctx := context.Background()
		account := env.seedAccount(t, "sign-error@example.com", "Str0ng-Pass!", constants.AccountStatusActive)
		env.seedGrant(t, account.ID, roleslug.Guardian, nil, nil)
		env.tokens.signErr = errors.New("signer down")
		_, err := env.useCase.Login(ctx, identitydto.LoginRequest{Email: "sign-error@example.com", Password: "Str0ng-Pass!"})
		if err == nil {
			t.Fatal("an access-token failure must be returned")
		}
	})

	t.Run("audit error", func(t *testing.T) {
		env := newLoginTestEnv(t)
		ctx := context.Background()
		account := env.seedAccount(t, "audit-error@example.com", "Str0ng-Pass!", constants.AccountStatusActive)
		env.seedGrant(t, account.ID, roleslug.Guardian, nil, nil)
		env.audit.err = errors.New("audit down")
		_, err := env.useCase.Login(ctx, identitydto.LoginRequest{Email: "audit-error@example.com", Password: "Str0ng-Pass!"})
		if err == nil {
			t.Fatal("an audit failure must be returned")
		}
	})
}

func TestGoogleExchangeCreationFailures(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*googleTestEnv)
	}{
		{name: "refresh token", setup: func(env *googleTestEnv) { env.tokens.refreshErr = errors.New("refresh down") }},
		{name: "access token", setup: func(env *googleTestEnv) { env.tokens.signErr = errors.New("sign down") }},
		{name: "account create", setup: func(env *googleTestEnv) { env.accounts.createErr = errors.New("insert failed") }},
		{name: "audit", setup: func(env *googleTestEnv) { env.audit.err = errors.New("audit down") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newGoogleTestEnv(t)
			env.oauth.identity = ports.OAuthIdentity{ProviderUserID: "google-fail", Email: "fail-" + strings.ReplaceAll(tc.name, " ", "-") + "@example.com", Name: "Fail"}
			tc.setup(env)
			_, err := env.useCase.Exchange(context.Background(), identitydto.GoogleExchangeRequest{Code: "code", RedirectURI: "http://localhost:3000", CodeVerifier: testCodeVerifier})
			if err == nil {
				t.Fatalf("Exchange must fail when %s fails", tc.name)
			}
		})
	}
}
