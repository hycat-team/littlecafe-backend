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
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// TestAccountInviteLifecycle proves the conditional accept/resend/revoke
// statements and expiry filtering against PostgreSQL. It runs only when
// TEST_DATABASE_DSN is set.
func TestAccountInviteLifecycle(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set; skipping PostgreSQL account-invite test")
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
	invites := NewAccountInviteRepository(gdb)

	inviter, err := entities.NewAccount("inviter-"+uuid.NewString()+"@example.com", "Inviter", nil, nil)
	if err != nil {
		t.Fatalf("NewAccount inviter: %v", err)
	}
	if err := accounts.Create(ctx, inviter); err != nil {
		t.Fatalf("create inviter: %v", err)
	}
	branch, err := entities.NewBranch("INV-"+uuid.NewString()[:8], "Invite Branch", nil, nil, nil)
	if err != nil {
		t.Fatalf("NewBranch: %v", err)
	}
	if err := branches.Create(ctx, branch); err != nil {
		t.Fatalf("create branch: %v", err)
	}

	now := time.Now().UTC()
	digest := "digest-" + uuid.NewString()
	invite, err := entities.NewAccountInvite("invitee@example.com", roleslug.Staff, branch.ID, inviter.ID, digest, now.Add(72*time.Hour))
	if err != nil {
		t.Fatalf("NewAccountInvite: %v", err)
	}
	if err := invites.Create(ctx, invite); err != nil {
		t.Fatalf("create invite: %v", err)
	}

	if accepted, err := invites.Accept(ctx, invite.ID, inviter.ID, now); err != nil || !accepted {
		t.Fatalf("Accept = %v, %v; want true", accepted, err)
	}
	if accepted, err := invites.Accept(ctx, invite.ID, inviter.ID, now); err != nil || accepted {
		t.Fatalf("second Accept = %v, %v; want false", accepted, err)
	}

	second, err := entities.NewAccountInvite("second@example.com", roleslug.Staff, branch.ID, inviter.ID, "digest-"+uuid.NewString(), now.Add(72*time.Hour))
	if err != nil {
		t.Fatalf("NewAccountInvite second: %v", err)
	}
	if err := invites.Create(ctx, second); err != nil {
		t.Fatalf("create second invite: %v", err)
	}
	newExpiry := now.Add(144 * time.Hour)
	if resent, err := invites.Resend(ctx, second.ID, now, newExpiry); err != nil || !resent {
		t.Fatalf("Resend = %v, %v; want true", resent, err)
	}
	stored, err := invites.GetByID(ctx, second.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if diff := stored.ExpiresAt.Sub(newExpiry); diff > time.Millisecond || diff < -time.Millisecond {
		t.Fatalf("expiry = %v, want %v", stored.ExpiresAt, newExpiry)
	}
	if revoked, err := invites.Revoke(ctx, second.ID, now); err != nil || !revoked {
		t.Fatalf("Revoke = %v, %v; want true", revoked, err)
	}
	if resent, err := invites.Resend(ctx, second.ID, now, newExpiry); err != nil || resent {
		t.Fatalf("Resend after revoke = %v, %v; want false", resent, err)
	}

	page, err := invites.List(ctx, repositories.AccountInviteFilter{Status: constants.InviteStatusAccepted, BranchID: &branch.ID}, repositories.AdminPageRequest{Page: 1, Limit: 20})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page.TotalItems != 1 {
		t.Fatalf("accepted invites = %d, want 1", page.TotalItems)
	}
}
