package persistence

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/usecase"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	shareddb "github.com/hycat-team/littlecafe-backend/shared/infrastructure/db"
)

// TestPasswordWriterTransaction proves the password update, token-version bump
// and optional session revoke share one PostgreSQL transaction. It runs only
// when TEST_DATABASE_DSN points at a disposable database.
func TestPasswordWriterTransaction(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set; skipping PostgreSQL password-writer test")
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
	sessions := NewRefreshSessionRepository(gdb)
	uow := shareddb.NewGormUnitOfWork(gdb)

	writer, err := usecase.NewPasswordWriter(usecase.PasswordWriterDeps{
		UnitOfWork:      uow,
		Accounts:        accounts,
		RefreshSessions: sessions,
	})
	if err != nil {
		t.Fatalf("NewPasswordWriter: %v", err)
	}

	initialHash := "argon2id-initial"
	account, err := entities.NewAccount("password-"+uuid.NewString()+"@example.com", "Password Guardian", &initialHash, nil)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	if err := accounts.Create(ctx, account); err != nil {
		t.Fatalf("create account: %v", err)
	}

	firstToken := "digest-first-" + uuid.NewString()
	first, err := entities.NewRefreshSession(account.ID, uuid.New(), firstToken, time.Now().UTC().Add(30*24*time.Hour))
	if err != nil {
		t.Fatalf("NewRefreshSession first: %v", err)
	}
	second, err := entities.NewRefreshSession(account.ID, uuid.New(), "digest-second-"+uuid.NewString(), time.Now().UTC().Add(30*24*time.Hour))
	if err != nil {
		t.Fatalf("NewRefreshSession second: %v", err)
	}
	if err := sessions.Create(ctx, first); err != nil {
		t.Fatalf("create first session: %v", err)
	}
	if err := sessions.Create(ctx, second); err != nil {
		t.Fatalf("create second session: %v", err)
	}

	if err := writer.SetPassword(ctx, account.ID, "argon2id-kept", false); err != nil {
		t.Fatalf("SetPassword(false): %v", err)
	}
	updated, err := accounts.GetByID(ctx, account.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if updated.PasswordHash == nil || *updated.PasswordHash != "argon2id-kept" || updated.TokenVersion != account.TokenVersion {
		t.Fatalf("logoutAllDevices=false must not bump token_version: hash %v version %d", updated.PasswordHash, updated.TokenVersion)
	}
	if _, err := sessions.GetActiveByTokenDigest(ctx, firstToken, time.Now().UTC()); err != nil {
		t.Fatalf("logoutAllDevices=false must keep the session: %v", err)
	}

	if err := writer.SetPassword(ctx, account.ID, "argon2id-revoked", true); err != nil {
		t.Fatalf("SetPassword(true): %v", err)
	}
	if _, err := sessions.GetActiveByTokenDigest(ctx, firstToken, time.Now().UTC()); err == nil {
		t.Fatal("logoutAllDevices=true must revoke every session")
	}
	if _, err := sessions.GetActiveByTokenDigest(ctx, second.TokenDigest, time.Now().UTC()); err == nil {
		t.Fatal("logoutAllDevices=true must revoke every session")
	}
	revoked, err := accounts.GetByID(ctx, account.ID)
	if err != nil {
		t.Fatalf("GetByID after revoke: %v", err)
	}
	if revoked.TokenVersion != account.TokenVersion+1 {
		t.Fatalf("logoutAllDevices=true token_version = %d, want %d", revoked.TokenVersion, account.TokenVersion+1)
	}
}
