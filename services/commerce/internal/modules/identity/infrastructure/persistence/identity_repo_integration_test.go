package persistence

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// TestIdentityRepositoryInvariants exercises the PostgreSQL-only guarantees that
// unit tests cannot cover: partial unique indexes, check constraints and the
// token-version/rotation updates. It runs only when TEST_DATABASE_DSN points at
// a disposable database; the migrations are applied in place.
func TestIdentityRepositoryInvariants(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set; skipping PostgreSQL repository integration test")
	}

	gdb, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		t.Fatalf("resolve test database connection: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	migrateCommerceTestDB(t, sqlDB)

	ctx := context.Background()
	accounts := NewAccountRepository(gdb)
	branches := NewBranchRepository(gdb)
	grants := NewRoleGrantRepository(gdb)
	children := NewChildProfileRepository(gdb)
	links := NewGuardianLinkRepository(gdb)
	sessions := NewRefreshSessionRepository(gdb)
	invites := NewAccountInviteRepository(gdb)

	t.Run("lower email uniqueness", func(t *testing.T) {
		first := createTestAccount(t, ctx, accounts, "Mixed.Case+"+uuid.NewString()+"@Example.COM")
		if _, err := accounts.GetByEmail(ctx, strings.ToLower(first.Email)); err != nil {
			t.Fatalf("GetByEmail must match lower(email): %v", err)
		}

		duplicateEmail := strings.ToLower(first.Email)
		duplicate, err := entities.NewAccount(duplicateEmail, "Duplicate", nil, nil)
		if err != nil {
			t.Fatalf("NewAccount: %v", err)
		}
		if err := accounts.Create(ctx, duplicate); err == nil {
			t.Fatal("a second account with the same lower(email) must violate the unique index")
		}
	})

	t.Run("partial unique active grants", func(t *testing.T) {
		account := createTestAccount(t, ctx, accounts, "grant-"+uuid.NewString()+"@example.com")
		branch := createTestBranch(t, ctx, branches, account.ID)

		guardianGrant, err := entities.NewRoleGrant(account.ID, roleslug.Guardian, nil, nil, nil)
		if err != nil {
			t.Fatalf("NewRoleGrant: %v", err)
		}
		if err := grants.Create(ctx, guardianGrant); err != nil {
			t.Fatalf("create guardian grant: %v", err)
		}
		duplicateGuardian, _ := entities.NewRoleGrant(account.ID, roleslug.Guardian, nil, nil, nil)
		if err := grants.Create(ctx, duplicateGuardian); err == nil {
			t.Fatal("a duplicate active branchless grant must be rejected")
		}
		if revoked, err := grants.Revoke(ctx, guardianGrant.ID, nil, time.Now().UTC(), nil); err != nil || !revoked {
			t.Fatalf("revoke guardian grant = %v/%v", revoked, err)
		}
		retryGuardian, _ := entities.NewRoleGrant(account.ID, roleslug.Guardian, nil, nil, nil)
		if err := grants.Create(ctx, retryGuardian); err != nil {
			t.Fatalf("a new active grant after revoke must be allowed: %v", err)
		}

		staffGrant, _ := entities.NewRoleGrant(account.ID, roleslug.Staff, &branch.ID, nil, nil)
		if err := grants.Create(ctx, staffGrant); err != nil {
			t.Fatalf("create staff grant: %v", err)
		}
		duplicateStaff, _ := entities.NewRoleGrant(account.ID, roleslug.Staff, &branch.ID, nil, nil)
		if err := grants.Create(ctx, duplicateStaff); err == nil {
			t.Fatal("a duplicate active branch grant must be rejected")
		}
		if revoked, err := grants.Revoke(ctx, staffGrant.ID, nil, time.Now().UTC(), nil); err != nil || !revoked {
			t.Fatalf("revoke staff grant = %v/%v", revoked, err)
		}
		retryStaff, _ := entities.NewRoleGrant(account.ID, roleslug.Staff, &branch.ID, nil, nil)
		if err := grants.Create(ctx, retryStaff); err != nil {
			t.Fatalf("a new active branch grant after revoke must be allowed: %v", err)
		}

		branchlessStaff, _ := entities.NewRoleGrant(account.ID, roleslug.Staff, nil, nil, nil)
		if err := grants.Create(ctx, branchlessStaff); err == nil {
			t.Fatal("STAFF without a branch must violate the role/branch check constraint")
		}
		branchedGuardian, _ := entities.NewRoleGrant(account.ID, roleslug.Guardian, &branch.ID, nil, nil)
		if err := grants.Create(ctx, branchedGuardian); err == nil {
			t.Fatal("GUARDIAN with a branch must violate the role/branch check constraint")
		}
	})

	t.Run("partial unique active guardian links", func(t *testing.T) {
		guardianA := createTestAccount(t, ctx, accounts, "guardian-a-"+uuid.NewString()+"@example.com")
		guardianB := createTestAccount(t, ctx, accounts, "guardian-b-"+uuid.NewString()+"@example.com")
		child, err := entities.NewChildProfile("Kid", time.Now().UTC().AddDate(-6, 0, 0), constants.GenderFemale, guardianA.ID)
		if err != nil {
			t.Fatalf("NewChildProfile: %v", err)
		}
		if err := children.Create(ctx, child); err != nil {
			t.Fatalf("create child: %v", err)
		}

		link, _ := entities.NewGuardianLink(guardianA.ID, child.ID)
		if err := links.Create(ctx, link); err != nil {
			t.Fatalf("create guardian link: %v", err)
		}
		duplicate, _ := entities.NewGuardianLink(guardianA.ID, child.ID)
		if err := links.Create(ctx, duplicate); err == nil {
			t.Fatal("a duplicate active guardian link must be rejected")
		}
		if revoked, err := links.Revoke(ctx, link.ID, time.Now().UTC()); err != nil || !revoked {
			t.Fatalf("revoke link = %v/%v", revoked, err)
		}
		if err := links.Create(ctx, duplicate); err != nil {
			t.Fatalf("a new active link after revoke must be allowed: %v", err)
		}
		secondGuardian, _ := entities.NewGuardianLink(guardianB.ID, child.ID)
		if err := links.Create(ctx, secondGuardian); err != nil {
			t.Fatalf("a second guardian may link to the same child: %v", err)
		}
		if active, err := links.ExistsActive(ctx, guardianA.ID, child.ID); err != nil || !active {
			t.Fatalf("ExistsActive = %v/%v, want true", active, err)
		}
	})

	t.Run("last active admin count", func(t *testing.T) {
		baseline, err := grants.CountActiveAdmins(ctx, nil)
		if err != nil {
			t.Fatalf("CountActiveAdmins baseline: %v", err)
		}

		admin := createTestAccount(t, ctx, accounts, "admin-"+uuid.NewString()+"@example.com")
		adminGrant, _ := entities.NewRoleGrant(admin.ID, roleslug.Admin, nil, nil, nil)
		if err := grants.Create(ctx, adminGrant); err != nil {
			t.Fatalf("create admin grant: %v", err)
		}
		if got, err := grants.CountActiveAdmins(ctx, nil); err != nil || got != baseline+1 {
			t.Fatalf("CountActiveAdmins = %d/%v, want %d", got, err, baseline+1)
		}
		if got, err := grants.CountActiveAdmins(ctx, &admin.ID); err != nil || got != baseline {
			t.Fatalf("CountActiveAdmins(exclude) = %d/%v, want %d", got, err, baseline)
		}

		if _, err := accounts.SetStatus(ctx, admin.ID, constants.AccountStatusDisabled); err != nil {
			t.Fatalf("disable admin: %v", err)
		}
		if got, err := grants.CountActiveAdmins(ctx, nil); err != nil || got != baseline {
			t.Fatalf("disabled admin must not count: %d/%v, want %d", got, err, baseline)
		}
		if _, err := accounts.SetStatus(ctx, admin.ID, constants.AccountStatusActive); err != nil {
			t.Fatalf("enable admin: %v", err)
		}
		if got, err := grants.CountActiveAdmins(ctx, nil); err != nil || got != baseline+1 {
			t.Fatalf("re-enabled admin must count: %d/%v, want %d", got, err, baseline+1)
		}
		if revoked, err := grants.Revoke(ctx, adminGrant.ID, nil, time.Now().UTC(), nil); err != nil || !revoked {
			t.Fatalf("revoke admin grant = %v/%v", revoked, err)
		}
		if got, err := grants.CountActiveAdmins(ctx, nil); err != nil || got != baseline {
			t.Fatalf("revoked admin must not count: %d/%v, want %d", got, err, baseline)
		}
		if revoked, err := grants.Revoke(ctx, adminGrant.ID, nil, time.Now().UTC(), nil); err != nil || revoked {
			t.Fatalf("second revoke = %v/%v, want false/nil", revoked, err)
		}
	})

	t.Run("refresh session lookup and rotation", func(t *testing.T) {
		account := createTestAccount(t, ctx, accounts, "refresh-"+uuid.NewString()+"@example.com")
		familyID := uuid.New()
		now := time.Now().UTC()
		digest := "digest-" + uuid.NewString()

		session, err := entities.NewRefreshSession(account.ID, familyID, digest, now.Add(time.Hour))
		if err != nil {
			t.Fatalf("NewRefreshSession: %v", err)
		}
		if err := sessions.Create(ctx, session); err != nil {
			t.Fatalf("create refresh session: %v", err)
		}
		active, err := sessions.GetActiveByTokenDigest(ctx, digest, now)
		if err != nil || active.ID != session.ID {
			t.Fatalf("GetActiveByTokenDigest = %+v/%v", active, err)
		}

		duplicate, _ := entities.NewRefreshSession(account.ID, familyID, digest, now.Add(time.Hour))
		if err := sessions.Create(ctx, duplicate); err == nil {
			t.Fatal("a duplicate token digest must violate the unique index")
		}

		rotated, err := sessions.Rotate(ctx, session.ID, now)
		if err != nil || !rotated {
			t.Fatalf("Rotate = %v/%v, want true", rotated, err)
		}
		if rotated, err := sessions.Rotate(ctx, session.ID, now); err != nil || rotated {
			t.Fatalf("second Rotate = %v/%v, want false", rotated, err)
		}
		stored, err := sessions.GetByTokenDigest(ctx, digest)
		if err != nil || stored.RotatedAt == nil {
			t.Fatalf("GetByTokenDigest after rotate = %+v/%v", stored, err)
		}
		if _, err := sessions.GetActiveByTokenDigest(ctx, digest, now); !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("a rotated session must not be active: %v", err)
		}

		nextDigest := "digest-" + uuid.NewString()
		next, _ := entities.NewRefreshSession(account.ID, familyID, nextDigest, now.Add(time.Hour))
		if err := sessions.Create(ctx, next); err != nil {
			t.Fatalf("create rotated session: %v", err)
		}
		if _, err := sessions.RevokeFamily(ctx, familyID, now); err != nil {
			t.Fatalf("RevokeFamily: %v", err)
		}
		if _, err := sessions.GetActiveByTokenDigest(ctx, nextDigest, now); !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("family sessions must be revoked: %v", err)
		}
		storedNext, err := sessions.GetByTokenDigest(ctx, nextDigest)
		if err != nil || storedNext.RevokedAt == nil {
			t.Fatalf("revoked session = %+v/%v", storedNext, err)
		}

		otherDigest := "digest-" + uuid.NewString()
		other, _ := entities.NewRefreshSession(account.ID, uuid.New(), otherDigest, now.Add(time.Hour))
		if err := sessions.Create(ctx, other); err != nil {
			t.Fatalf("create other session: %v", err)
		}
		if _, err := sessions.RevokeAllByAccount(ctx, account.ID, now); err != nil {
			t.Fatalf("RevokeAllByAccount: %v", err)
		}
		if _, err := sessions.GetActiveByTokenDigest(ctx, otherDigest, now); !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("all account sessions must be revoked: %v", err)
		}
	})

	t.Run("invite lookup and status", func(t *testing.T) {
		inviter := createTestAccount(t, ctx, accounts, "inviter-"+uuid.NewString()+"@example.com")
		branch := createTestBranch(t, ctx, branches, inviter.ID)
		email := "Invitee-" + uuid.NewString() + "@Example.com"
		tokenDigest := "invite-" + uuid.NewString()
		now := time.Now().UTC()

		invite, err := entities.NewAccountInvite(email, roleslug.Staff, branch.ID, inviter.ID, tokenDigest, now.Add(72*time.Hour))
		if err != nil {
			t.Fatalf("NewAccountInvite: %v", err)
		}
		if err := invites.Create(ctx, invite); err != nil {
			t.Fatalf("create invite: %v", err)
		}
		found, err := invites.GetByTokenDigest(ctx, tokenDigest)
		if err != nil || found.ID != invite.ID || found.Status != constants.InviteStatusPending {
			t.Fatalf("GetByTokenDigest = %+v/%v", found, err)
		}
		page, err := invites.List(
			ctx,
			domainrepositories.AccountInviteFilter{Email: strings.ToLower(email)},
			domainrepositories.AdminPageRequest{Page: 1, Limit: 20},
		)
		if err != nil || page.TotalItems == 0 {
			t.Fatalf("List by lower(email) = %+v/%v", page, err)
		}

		if accepted, err := invites.Accept(ctx, invite.ID, inviter.ID, now); err != nil || !accepted {
			t.Fatalf("Accept = %v/%v", accepted, err)
		}
		accepted, err := invites.GetByID(ctx, invite.ID)
		if err != nil || accepted.Status != constants.InviteStatusAccepted || accepted.AcceptedAt == nil || accepted.AcceptedBy == nil {
			t.Fatalf("accepted invite = %+v/%v", accepted, err)
		}
		if accepted, err := invites.Accept(ctx, invite.ID, inviter.ID, now); err != nil || accepted {
			t.Fatalf("second Accept = %v/%v, want false", accepted, err)
		}

		secondDigest := "invite-" + uuid.NewString()
		second, _ := entities.NewAccountInvite("second-"+uuid.NewString()+"@example.com", roleslug.Manager, branch.ID, inviter.ID, secondDigest, now.Add(72*time.Hour))
		if err := invites.Create(ctx, second); err != nil {
			t.Fatalf("create second invite: %v", err)
		}
		extended := now.Truncate(time.Microsecond).Add(144 * time.Hour)
		if resent, err := invites.Resend(ctx, second.ID, now, extended); err != nil || !resent {
			t.Fatalf("Resend = %v/%v", resent, err)
		}
		resent, _ := invites.GetByID(ctx, second.ID)
		if !resent.ExpiresAt.Equal(extended) {
			t.Fatalf("resend expiry = %v, want %v", resent.ExpiresAt, extended)
		}
		if revoked, err := invites.Revoke(ctx, second.ID, now); err != nil || !revoked {
			t.Fatalf("Revoke = %v/%v", revoked, err)
		}
		revoked, _ := invites.GetByID(ctx, second.ID)
		if revoked.Status != constants.InviteStatusRevoked || revoked.RevokedAt == nil {
			t.Fatalf("revoked invite = %+v", revoked)
		}
		if revoked, err := invites.Revoke(ctx, second.ID, now); err != nil || revoked {
			t.Fatalf("second Revoke = %v/%v, want false", revoked, err)
		}

		expiredDigest := "invite-" + uuid.NewString()
		expired, _ := entities.NewAccountInvite("expired-"+uuid.NewString()+"@example.com", roleslug.Staff, branch.ID, inviter.ID, expiredDigest, now.Add(-time.Hour))
		if err := invites.Create(ctx, expired); err != nil {
			t.Fatalf("create expired invite: %v", err)
		}
		if accepted, err := invites.Accept(ctx, expired.ID, inviter.ID, now); err != nil || accepted {
			t.Fatalf("expired Accept = %v/%v, want false", accepted, err)
		}
		if resent, err := invites.Resend(ctx, expired.ID, now, now.Add(72*time.Hour)); err != nil || resent {
			t.Fatalf("expired Resend = %v/%v, want false", resent, err)
		}

		duplicate, _ := entities.NewAccountInvite("duplicate-"+uuid.NewString()+"@example.com", roleslug.Staff, branch.ID, inviter.ID, tokenDigest, now.Add(72*time.Hour))
		if err := invites.Create(ctx, duplicate); err == nil {
			t.Fatal("a duplicate invite token digest must violate the unique index")
		}
	})

	t.Run("token version bumps", func(t *testing.T) {
		account := createTestAccount(t, ctx, accounts, "version-"+uuid.NewString()+"@example.com")
		if account.TokenVersion != 0 {
			t.Fatalf("initial TokenVersion = %d, want 0", account.TokenVersion)
		}

		version, err := accounts.IncrementTokenVersion(ctx, account.ID)
		if err != nil || version != 1 {
			t.Fatalf("IncrementTokenVersion = %d/%v, want 1", version, err)
		}
		version, err = accounts.UpdatePassword(ctx, account.ID, "new-password-hash", true)
		if err != nil || version != 2 {
			t.Fatalf("UpdatePassword version = %d/%v, want 2", version, err)
		}
		version, err = accounts.SetStatus(ctx, account.ID, constants.AccountStatusDisabled)
		if err != nil || version != 3 {
			t.Fatalf("disable version = %d/%v, want 3", version, err)
		}
		version, err = accounts.SetStatus(ctx, account.ID, constants.AccountStatusActive)
		if err != nil || version != 4 {
			t.Fatalf("enable version = %d/%v, want 4", version, err)
		}

		stored, err := accounts.GetByID(ctx, account.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if stored.TokenVersion != 4 || stored.Status != constants.AccountStatusActive {
			t.Fatalf("stored account = %+v", stored)
		}
		if stored.PasswordHash == nil || *stored.PasswordHash != "new-password-hash" {
			t.Fatalf("PasswordHash = %v", stored.PasswordHash)
		}
	})
}

func migrateCommerceTestDB(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("goose.SetDialect: %v", err)
	}
	// Commerce and Platform integration tests may share one disposable
	// database, so each service keeps its own goose version table.
	goose.SetTableName("goose_commerce")
	if err := goose.Up(sqlDB, commerceMigrationsDir(t)); err != nil {
		t.Fatalf("apply Commerce migrations: %v", err)
	}
}

func commerceMigrationsDir(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("resolve working directory: %v", err)
	}
	for {
		candidate := filepath.Join(dir, "database", "migrations")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("cannot find services/commerce/database/migrations above %s", dir)
			return ""
		}
		dir = parent
	}
}

func createTestAccount(t *testing.T, ctx context.Context, repo interface {
	Create(context.Context, *entities.Account) error
}, email string) *entities.Account {
	t.Helper()
	account, err := entities.NewAccount(email, "Test User", nil, nil)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	if err := repo.Create(ctx, account); err != nil {
		t.Fatalf("create account %q: %v", email, err)
	}
	return account
}

func createTestBranch(t *testing.T, ctx context.Context, repo interface {
	Create(context.Context, *entities.Branch) error
}, createdBy uuid.UUID) *entities.Branch {
	t.Helper()
	branch, err := entities.NewBranch("BR"+strings.ToUpper(uuid.NewString()[:8]), "Test Branch", nil, nil, &createdBy)
	if err != nil {
		t.Fatalf("NewBranch: %v", err)
	}
	if err := repo.Create(ctx, branch); err != nil {
		t.Fatalf("create branch: %v", err)
	}
	return branch
}
