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
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// TestRoleGrantHistoryAndBranchStatus proves the partial unique active grant,
// revoke history and branch disable statement against PostgreSQL. It runs only
// when TEST_DATABASE_DSN points at a disposable database.
func TestRoleGrantHistoryAndBranchStatus(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set; skipping PostgreSQL role/branch test")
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
	grants := NewRoleGrantRepository(gdb)
	branches := NewBranchRepository(gdb)

	account, err := entities.NewAccount("role-"+uuid.NewString()+"@example.com", "Role Account", nil, nil)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	if err := accounts.Create(ctx, account); err != nil {
		t.Fatalf("create account: %v", err)
	}

	branch, err := entities.NewBranch("BR-"+uuid.NewString()[:8], "Integration Branch", nil, nil, nil)
	if err != nil {
		t.Fatalf("NewBranch: %v", err)
	}
	if err := branches.Create(ctx, branch); err != nil {
		t.Fatalf("create branch: %v", err)
	}

	grant, err := entities.NewRoleGrant(account.ID, roleslug.Staff, &branch.ID, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	if err := grants.Create(ctx, grant); err != nil {
		t.Fatalf("create grant: %v", err)
	}
	active, err := grants.ExistsActive(ctx, account.ID, roleslug.Staff, &branch.ID)
	if err != nil || !active {
		t.Fatalf("ExistsActive = %v, %v; want true", active, err)
	}

	revoked, err := grants.Revoke(ctx, grant.ID, nil, time.Now().UTC(), nil)
	if err != nil || !revoked {
		t.Fatalf("Revoke = %v, %v; want true", revoked, err)
	}
	history, err := grants.ListByAccount(ctx, account.ID)
	if err != nil {
		t.Fatalf("ListByAccount: %v", err)
	}
	if len(history) != 1 || history[0].RevokedAt == nil {
		t.Fatalf("history = %+v", history)
	}
	active, err = grants.ExistsActive(ctx, account.ID, roleslug.Staff, &branch.ID)
	if err != nil || active {
		t.Fatalf("ExistsActive after revoke = %v, %v; want false", active, err)
	}

	replacement, err := entities.NewRoleGrant(account.ID, roleslug.Staff, &branch.ID, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant replacement: %v", err)
	}
	if err := grants.Create(ctx, replacement); err != nil {
		t.Fatalf("create replacement grant: %v", err)
	}

	if err := branches.SetStatus(ctx, branch.ID, constants.BranchStatusDisabled, timePtr(time.Now().UTC())); err != nil {
		t.Fatalf("SetStatus: %v", err)
	}
	stored, err := branches.GetByID(ctx, branch.ID)
	if err != nil {
		t.Fatalf("GetByID branch: %v", err)
	}
	if stored.Status != constants.BranchStatusDisabled || stored.DisabledAt == nil {
		t.Fatalf("stored branch = %+v", stored)
	}
}

func timePtr(value time.Time) *time.Time { return &value }
