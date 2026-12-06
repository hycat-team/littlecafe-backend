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

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
)

// TestRefreshSessionRotationReuseAndRevoke proves the conditional rotate, reuse
// lookup and family/account revoke statements against PostgreSQL. It runs only
// when TEST_DATABASE_DSN points at a disposable database.
func TestRefreshSessionRotationReuseAndRevoke(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set; skipping PostgreSQL refresh-session test")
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

	account, err := entities.NewAccount("session-"+uuid.NewString()+"@example.com", "Session Guardian", nil, nil)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	if err := accounts.Create(ctx, account); err != nil {
		t.Fatalf("create account: %v", err)
	}

	now := time.Now().UTC()
	familyA := uuid.New()
	firstDigest := "digest-first-" + uuid.NewString()
	first, err := entities.NewRefreshSession(account.ID, familyA, firstDigest, now.Add(30*24*time.Hour))
	if err != nil {
		t.Fatalf("NewRefreshSession: %v", err)
	}
	if err := sessions.Create(ctx, first); err != nil {
		t.Fatalf("create first session: %v", err)
	}

	rotated, err := sessions.Rotate(ctx, first.ID, now)
	if err != nil || !rotated {
		t.Fatalf("first rotate = %v, %v; want true", rotated, err)
	}
	rotated, err = sessions.Rotate(ctx, first.ID, now.Add(time.Second))
	if err != nil || rotated {
		t.Fatalf("second rotate = %v, %v; want false", rotated, err)
	}

	stored, err := sessions.GetByTokenDigest(ctx, firstDigest)
	if err != nil {
		t.Fatalf("GetByTokenDigest: %v", err)
	}
	if stored.RotatedAt == nil {
		t.Fatal("rotated session must keep rotated_at for reuse detection")
	}
	if _, err := sessions.GetActiveByTokenDigest(ctx, firstDigest, now); err == nil {
		t.Fatal("a rotated session must not match GetActiveByTokenDigest")
	}

	siblingDigest := "digest-sibling-" + uuid.NewString()
	sibling, err := entities.NewRefreshSession(account.ID, familyA, siblingDigest, now.Add(30*24*time.Hour))
	if err != nil {
		t.Fatalf("NewRefreshSession sibling: %v", err)
	}
	if err := sessions.Create(ctx, sibling); err != nil {
		t.Fatalf("create sibling: %v", err)
	}

	otherFamily := uuid.New()
	otherDigest := "digest-other-" + uuid.NewString()
	other, err := entities.NewRefreshSession(account.ID, otherFamily, otherDigest, now.Add(30*24*time.Hour))
	if err != nil {
		t.Fatalf("NewRefreshSession other: %v", err)
	}
	if err := sessions.Create(ctx, other); err != nil {
		t.Fatalf("create other: %v", err)
	}

	changed, err := sessions.RevokeFamily(ctx, familyA, now)
	if err != nil {
		t.Fatalf("RevokeFamily: %v", err)
	}
	if changed != 2 {
		t.Fatalf("RevokeFamily changed = %d, want 2 (rotated + sibling)", changed)
	}
	if _, err := sessions.GetActiveByTokenDigest(ctx, siblingDigest, now); err == nil {
		t.Fatal("family revoke must invalidate the active sibling")
	}
	if _, err := sessions.GetActiveByTokenDigest(ctx, otherDigest, now); err != nil {
		t.Fatalf("another family must stay active: %v", err)
	}

	changed, err = sessions.RevokeAllByAccount(ctx, account.ID, now)
	if err != nil {
		t.Fatalf("RevokeAllByAccount: %v", err)
	}
	if changed != 1 {
		t.Fatalf("RevokeAllByAccount changed = %d, want 1 (other family)", changed)
	}
	if _, err := sessions.GetActiveByTokenDigest(ctx, otherDigest, now); err == nil {
		t.Fatal("account revoke must invalidate every remaining session")
	}
}
