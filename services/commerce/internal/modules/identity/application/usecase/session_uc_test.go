package usecase

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

type sessionTestEnv struct {
	useCase   *SessionUseCase
	clock     *testClock
	accounts  *fakeAccountRepository
	grants    *fakeRoleGrantRepository
	sessions  *fakeRefreshSessionRepository
	authState *fakeAuthStateStore
	blacklist *fakeTokenBlacklist
	tokens    *fakeTokenService
	audit     *fakeAuditRecorder
	uow       *fakeUnitOfWork
}

func newSessionTestEnv(t *testing.T) *sessionTestEnv {
	t.Helper()

	clock := newTestClock()
	uow := &fakeUnitOfWork{}
	env := &sessionTestEnv{
		clock:     clock,
		accounts:  newFakeAccountRepository(),
		grants:    newFakeRoleGrantRepository(),
		sessions:  newFakeRefreshSessionRepository(uow),
		authState: newFakeAuthStateStore(),
		blacklist: newFakeTokenBlacklist(),
		tokens:    newFakeTokenService(),
		audit:     newFakeAuditRecorder(uow),
		uow:       uow,
	}

	useCase, err := NewSessionUseCase(SessionUseCaseDeps{
		UnitOfWork:      uow,
		Accounts:        env.accounts,
		RoleGrants:      env.grants,
		RefreshSessions: env.sessions,
		AuthState:       env.authState,
		Tokens:          env.tokens,
		Blacklist:       env.blacklist,
		Audit:           env.audit,
		AccessTokenTTL:  15 * time.Minute,
		Now:             clock.Now,
	})
	if err != nil {
		t.Fatalf("NewSessionUseCase: %v", err)
	}
	env.useCase = useCase
	return env
}

func sessionStringPtr(value string) *string { return &value }

func seedSessionAccount(t *testing.T, env *sessionTestEnv) *entities.Account {
	t.Helper()

	account, err := entities.NewAccount(
		"guardian@example.com",
		"Guardian One",
		sessionStringPtr("password-hash"),
		sessionStringPtr("+84901234567"),
	)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	env.accounts.put(account)

	grant, err := entities.NewRoleGrant(account.ID, roleslug.Guardian, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	env.grants.grants = append(env.grants.grants, grant)
	return account
}

func seedRefreshSession(t *testing.T, env *sessionTestEnv, accountID, familyID uuid.UUID, token string, expiresAt time.Time) *entities.RefreshSession {
	t.Helper()

	session, err := entities.NewRefreshSession(accountID, familyID, env.tokens.DigestRefreshToken(token), expiresAt)
	if err != nil {
		t.Fatalf("NewRefreshSession: %v", err)
	}
	if err := env.sessions.Create(context.Background(), session); err != nil {
		t.Fatalf("create session: %v", err)
	}
	return session
}

func wantStatus(t *testing.T, err error, status int) {
	t.Helper()
	appErr := apperror.From(err)
	if appErr == nil {
		t.Fatalf("error = %v, want apperror status %d", err, status)
	}
	if appErr.Status != status {
		t.Fatalf("error status = %d (%v), want %d", appErr.Status, err, status)
	}
}

func TestSessionRefreshRotatesAndReissues(t *testing.T) {
	env := newSessionTestEnv(t)
	account := seedSessionAccount(t, env)
	familyID, _ := uuid.NewV7()
	old := seedRefreshSession(t, env, account.ID, familyID, "refresh-old", env.clock.Now().Add(24*time.Hour))
	env.tokens.queueRefresh(&ports.IssuedRefreshToken{
		Token:     "refresh-new",
		Digest:    "refresh-new-digest",
		ExpiresAt: env.clock.Now().Add(30 * 24 * time.Hour),
		ExpiresIn: 30 * 24 * time.Hour,
	})

	result, err := env.useCase.Refresh(context.Background(), "refresh-old")
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if result.TokenType != "Bearer" || result.AccessToken != "access-token" || result.RefreshToken != "refresh-new" {
		t.Fatalf("token response = %+v", result)
	}
	if result.Account.ID != account.ID {
		t.Fatalf("token account = %s, want %s", result.Account.ID, account.ID)
	}
	if old.RotatedAt == nil {
		t.Fatal("the presented session must be marked rotated")
	}
	created := env.sessions.byDigest["refresh-new-digest"]
	if created == nil {
		t.Fatal("new refresh session was not persisted")
	}
	if created.FamilyID != familyID || created.AccountID != account.ID {
		t.Fatalf("new session family/account = %s/%s", created.FamilyID, created.AccountID)
	}
	if len(env.sessions.createdInTx) != 2 || !env.sessions.createdInTx[1] {
		t.Fatalf("rotation create must run in the unit of work: %v", env.sessions.createdInTx)
	}
	if env.tokens.signCalls != 1 {
		t.Fatalf("access token signs = %d, want 1", env.tokens.signCalls)
	}
	if env.tokens.lastAccessInput.TokenVersion != account.TokenVersion {
		t.Fatalf("access token version = %d, want %d", env.tokens.lastAccessInput.TokenVersion, account.TokenVersion)
	}
	if len(env.tokens.lastAccessInput.Roles) != 1 || env.tokens.lastAccessInput.Roles[0].Role != roleslug.Guardian {
		t.Fatalf("access token roles = %+v", env.tokens.lastAccessInput.Roles)
	}
}

func TestSessionRefreshReuseRevokesFamily(t *testing.T) {
	env := newSessionTestEnv(t)
	account := seedSessionAccount(t, env)
	familyID, _ := uuid.NewV7()
	rotatedAt := env.clock.Now().Add(-time.Minute)
	old := seedRefreshSession(t, env, account.ID, familyID, "refresh-old", env.clock.Now().Add(24*time.Hour))
	old.RotatedAt = &rotatedAt
	sibling := seedRefreshSession(t, env, account.ID, familyID, "refresh-sibling", env.clock.Now().Add(24*time.Hour))

	_, err := env.useCase.Refresh(context.Background(), "refresh-old")
	wantStatus(t, err, http.StatusUnauthorized)

	if sibling.RevokedAt == nil {
		t.Fatal("reuse must revoke every active session in the family")
	}
	if len(env.audit.entries) != 1 {
		t.Fatalf("audit entries = %d, want 1", len(env.audit.entries))
	}
	entry := env.audit.entries[0]
	if entry.Action != auditActionSessionRefreshReuse || entry.TargetID != familyID.String() {
		t.Fatalf("reuse audit = %+v", entry)
	}
	if !env.audit.inTx[0] {
		t.Fatal("reuse audit must be written inside the unit of work")
	}
}

func TestSessionRefreshConcurrentRotationRejectsAndRevokes(t *testing.T) {
	env := newSessionTestEnv(t)
	account := seedSessionAccount(t, env)
	familyID, _ := uuid.NewV7()
	session := seedRefreshSession(t, env, account.ID, familyID, "refresh-old", env.clock.Now().Add(24*time.Hour))
	sibling := seedRefreshSession(t, env, account.ID, familyID, "refresh-sibling", env.clock.Now().Add(24*time.Hour))

	rotated := false
	env.sessions.rotateOverride = &rotated

	_, err := env.useCase.Refresh(context.Background(), "refresh-old")
	wantStatus(t, err, http.StatusUnauthorized)

	if session.RevokedAt != nil {
		t.Fatal("a lost rotation must not revoke the presented row directly")
	}
	if sibling.RevokedAt == nil {
		t.Fatal("a lost rotation must revoke the family")
	}
	if env.sessions.byDigest["refresh-new-digest"] != nil {
		t.Fatal("a lost rotation must not persist a new session")
	}
}

func TestSessionRefreshRejectsRevokedExpiredAndUnknownTokens(t *testing.T) {
	cases := map[string]func(env *sessionTestEnv, session *entities.RefreshSession){
		"revoked": func(env *sessionTestEnv, session *entities.RefreshSession) {
			now := env.clock.Now()
			session.RevokedAt = &now
		},
		"expired": func(env *sessionTestEnv, session *entities.RefreshSession) {
			session.ExpiresAt = env.clock.Now().Add(-time.Second)
		},
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			env := newSessionTestEnv(t)
			account := seedSessionAccount(t, env)
			familyID, _ := uuid.NewV7()
			session := seedRefreshSession(t, env, account.ID, familyID, "refresh-old", env.clock.Now().Add(24*time.Hour))
			mutate(env, session)

			_, err := env.useCase.Refresh(context.Background(), "refresh-old")
			wantStatus(t, err, http.StatusUnauthorized)
		})
	}

	t.Run("unknown", func(t *testing.T) {
		env := newSessionTestEnv(t)
		_, err := env.useCase.Refresh(context.Background(), "missing")
		wantStatus(t, err, http.StatusUnauthorized)
	})

	t.Run("blank", func(t *testing.T) {
		env := newSessionTestEnv(t)
		_, err := env.useCase.Refresh(context.Background(), "   ")
		wantStatus(t, err, http.StatusUnauthorized)
	})
}

func TestSessionRefreshRejectsDisabledAccountAndMissingGrant(t *testing.T) {
	t.Run("disabled", func(t *testing.T) {
		env := newSessionTestEnv(t)
		account := seedSessionAccount(t, env)
		account.Status = constants.AccountStatusDisabled
		familyID, _ := uuid.NewV7()
		seedRefreshSession(t, env, account.ID, familyID, "refresh-old", env.clock.Now().Add(24*time.Hour))

		_, err := env.useCase.Refresh(context.Background(), "refresh-old")
		wantStatus(t, err, http.StatusForbidden)
	})

	t.Run("no active grant", func(t *testing.T) {
		env := newSessionTestEnv(t)
		account := seedSessionAccount(t, env)
		env.grants.grants = nil
		familyID, _ := uuid.NewV7()
		seedRefreshSession(t, env, account.ID, familyID, "refresh-old", env.clock.Now().Add(24*time.Hour))

		_, err := env.useCase.Refresh(context.Background(), "refresh-old")
		wantStatus(t, err, http.StatusForbidden)
	})
}

func TestSessionLogoutRevokesCurrentFamilyAndBlacklistsAccessToken(t *testing.T) {
	env := newSessionTestEnv(t)
	account := seedSessionAccount(t, env)
	familyA, _ := uuid.NewV7()
	familyB, _ := uuid.NewV7()
	current := seedRefreshSession(t, env, account.ID, familyA, "refresh-a", env.clock.Now().Add(24*time.Hour))
	otherFamily := seedRefreshSession(t, env, account.ID, familyB, "refresh-b", env.clock.Now().Add(24*time.Hour))

	if err := env.useCase.Logout(context.Background(), account.ID, "access-a", "refresh-a"); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if current.RevokedAt == nil {
		t.Fatal("current family must be revoked")
	}
	if otherFamily.RevokedAt != nil {
		t.Fatal("logout current must not revoke another family")
	}
	if got := env.blacklist.tokens["access-a"]; got != 15*time.Minute {
		t.Fatalf("blacklist TTL = %v, want 15m", got)
	}
}

func TestSessionLogoutWithoutRefreshTokenStillRevokesAccessToken(t *testing.T) {
	env := newSessionTestEnv(t)
	account := seedSessionAccount(t, env)

	if err := env.useCase.Logout(context.Background(), account.ID, "access-a", ""); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if got := env.blacklist.tokens["access-a"]; got != 15*time.Minute {
		t.Fatalf("blacklist TTL = %v, want 15m", got)
	}
}

func TestSessionLogoutRejectsAnotherAccountsRefreshToken(t *testing.T) {
	env := newSessionTestEnv(t)
	account := seedSessionAccount(t, env)
	other, err := entities.NewAccount("other@example.com", "Other", nil, nil)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	env.accounts.put(other)
	familyID, _ := uuid.NewV7()
	session := seedRefreshSession(t, env, other.ID, familyID, "refresh-other", env.clock.Now().Add(24*time.Hour))

	err = env.useCase.Logout(context.Background(), account.ID, "access-a", "refresh-other")
	wantStatus(t, err, http.StatusUnauthorized)
	if session.RevokedAt != nil {
		t.Fatal("logout must not revoke another account's family")
	}
}

func TestSessionLogoutAllRevokesAllBumpsVersionAndClearsCache(t *testing.T) {
	env := newSessionTestEnv(t)
	account := seedSessionAccount(t, env)
	account.TokenVersion = 4
	familyA, _ := uuid.NewV7()
	familyB, _ := uuid.NewV7()
	first := seedRefreshSession(t, env, account.ID, familyA, "refresh-a", env.clock.Now().Add(24*time.Hour))
	second := seedRefreshSession(t, env, account.ID, familyB, "refresh-b", env.clock.Now().Add(24*time.Hour))
	if err := env.authState.Set(context.Background(), account.ID, ports.AuthState{Version: 4, Status: constants.AccountStatusActive}); err != nil {
		t.Fatalf("seed auth state: %v", err)
	}

	if err := env.useCase.LogoutAll(context.Background(), account.ID, "access-a"); err != nil {
		t.Fatalf("LogoutAll: %v", err)
	}
	if account.TokenVersion != 5 {
		t.Fatalf("token version = %d, want 5", account.TokenVersion)
	}
	if first.RevokedAt == nil || second.RevokedAt == nil {
		t.Fatal("logout-all must revoke every session")
	}
	if len(env.authState.deleted) != 1 || env.authState.deleted[0] != account.ID {
		t.Fatalf("auth state deletes = %v", env.authState.deleted)
	}
	if len(env.audit.entries) != 1 || env.audit.entries[0].Action != auditActionSessionLogoutAll {
		t.Fatalf("logout-all audit = %+v", env.audit.entries)
	}
	if !env.audit.inTx[0] {
		t.Fatal("logout-all audit must be written inside the unit of work")
	}
	if got := env.blacklist.tokens["access-a"]; got != 15*time.Minute {
		t.Fatalf("blacklist TTL = %v, want 15m", got)
	}
}

func TestSessionErrorBranches(t *testing.T) {
	t.Run("refresh missing account", func(t *testing.T) {
		env := newSessionTestEnv(t)
		familyID, _ := uuid.NewV7()
		seedRefreshSession(t, env, uuid.New(), familyID, "refresh-old", env.clock.Now().Add(time.Hour))
		_, err := env.useCase.Refresh(context.Background(), "refresh-old")
		wantStatus(t, err, http.StatusUnauthorized)
	})
	t.Run("refresh token generation failure", func(t *testing.T) {
		env := newSessionTestEnv(t)
		account := seedSessionAccount(t, env)
		familyID, _ := uuid.NewV7()
		seedRefreshSession(t, env, account.ID, familyID, "refresh-old", env.clock.Now().Add(time.Hour))
		env.tokens.refreshErr = errors.New("random failed")
		_, err := env.useCase.Refresh(context.Background(), "refresh-old")
		if err == nil {
			t.Fatal("refresh token failure must be returned")
		}
	})
	t.Run("logout blacklist failure", func(t *testing.T) {
		env := newSessionTestEnv(t)
		account := seedSessionAccount(t, env)
		env.blacklist.err = errors.New("redis down")
		err := env.useCase.Logout(context.Background(), account.ID, "access-a", "")
		wantStatus(t, err, http.StatusServiceUnavailable)
	})
	t.Run("logout-all cache failure", func(t *testing.T) {
		env := newSessionTestEnv(t)
		account := seedSessionAccount(t, env)
		env.authState.delErr = errors.New("redis down")
		err := env.useCase.LogoutAll(context.Background(), account.ID, "access-a")
		wantStatus(t, err, http.StatusServiceUnavailable)
	})
}

func TestSessionUseCaseRejectsMissingDeps(t *testing.T) {
	deps := SessionUseCaseDeps{}
	if _, err := NewSessionUseCase(deps); err == nil {
		t.Fatal("missing dependencies must be rejected")
	}
}

func TestSessionTokenResponseKeepsRefreshExpiryFromTokenService(t *testing.T) {
	env := newSessionTestEnv(t)
	account := seedSessionAccount(t, env)
	familyID, _ := uuid.NewV7()
	seedRefreshSession(t, env, account.ID, familyID, "refresh-old", env.clock.Now().Add(24*time.Hour))
	expiresAt := env.clock.Now().Add(30 * 24 * time.Hour)
	env.tokens.queueRefresh(&ports.IssuedRefreshToken{
		Token:     "refresh-new",
		Digest:    "refresh-new-digest",
		ExpiresAt: expiresAt,
		ExpiresIn: 30 * 24 * time.Hour,
	})

	result, err := env.useCase.Refresh(context.Background(), "refresh-old")
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	var _ identitydto.TokenResponse = *result
	if result.RefreshTokenExpiresInSeconds != int((30 * 24 * time.Hour).Seconds()) {
		t.Fatalf("refresh expiry seconds = %d", result.RefreshTokenExpiresInSeconds)
	}
}
