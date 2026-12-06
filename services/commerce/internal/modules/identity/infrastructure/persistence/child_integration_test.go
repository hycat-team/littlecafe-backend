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

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
)

// TestChildGuardianLinkOwnership proves the partial unique active link and the
// guardian-scoped child list. It runs only when TEST_DATABASE_DSN is set.
func TestChildGuardianLinkOwnership(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set; skipping PostgreSQL child test")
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
	children := NewChildProfileRepository(gdb)
	links := NewGuardianLinkRepository(gdb)

	phone := "+84901234567"
	guardian, err := entities.NewAccount("child-"+uuid.NewString()+"@example.com", "Guardian", nil, &phone)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	if err := accounts.Create(ctx, guardian); err != nil {
		t.Fatalf("create guardian: %v", err)
	}

	child, err := entities.NewChildProfile("Bé An", time.Date(2020, time.May, 1, 0, 0, 0, 0, time.UTC), constants.GenderFemale, guardian.ID)
	if err != nil {
		t.Fatalf("NewChildProfile: %v", err)
	}
	if err := children.Create(ctx, child); err != nil {
		t.Fatalf("create child: %v", err)
	}

	first, err := entities.NewGuardianLink(guardian.ID, child.ID)
	if err != nil {
		t.Fatalf("NewGuardianLink: %v", err)
	}
	if err := links.Create(ctx, first); err != nil {
		t.Fatalf("create link: %v", err)
	}
	duplicate, err := entities.NewGuardianLink(guardian.ID, child.ID)
	if err != nil {
		t.Fatalf("NewGuardianLink duplicate: %v", err)
	}
	if err := links.Create(ctx, duplicate); err == nil {
		t.Fatal("a duplicate active link must violate the partial unique index")
	}

	page, err := children.ListByGuardian(ctx, guardian.ID, repositories.CursorPageRequest{Limit: 20})
	if err != nil {
		t.Fatalf("ListByGuardian: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != child.ID {
		t.Fatalf("children = %+v", page.Items)
	}

	revoked, err := links.Revoke(ctx, first.ID, time.Now().UTC())
	if err != nil || !revoked {
		t.Fatalf("Revoke = %v, %v", revoked, err)
	}
	replacement, err := entities.NewGuardianLink(guardian.ID, child.ID)
	if err != nil {
		t.Fatalf("NewGuardianLink replacement: %v", err)
	}
	if err := links.Create(ctx, replacement); err != nil {
		t.Fatalf("create replacement link: %v", err)
	}
}
