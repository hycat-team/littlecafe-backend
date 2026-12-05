package persistence

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	infraaudit "github.com/hycat-team/littlecafe-backend/shared/infrastructure/audit"
	shareddb "github.com/hycat-team/littlecafe-backend/shared/infrastructure/db"
	sharedmessaging "github.com/hycat-team/littlecafe-backend/shared/infrastructure/messaging"
)

// TestIdentityAccountTransactionRace proves the lower(email) unique index plus
// the unit of work keep the confirm transaction atomic when two requests race to
// create the same account. The loser must roll back its grant, refresh session
// and outbox row instead of leaving orphans. It runs only when TEST_DATABASE_DSN
// points at a disposable database; migrations are applied in place.
func TestIdentityAccountTransactionRace(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set; skipping PostgreSQL transaction race test")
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
	sessions := NewRefreshSessionRepository(gdb)
	outbox := sharedmessaging.NewOutboxRepository(gdb)
	auditRecorder := infraaudit.NewDBRecorder(gdb)
	uow := shareddb.NewGormUnitOfWork(gdb)

	email := "race-" + uuid.NewString() + "@example.com"
	registrationID := uuid.New()
	now := time.Now().UTC()

	confirm := func() error {
		account, err := entities.NewAccount(email, "Race Guardian", nil, nil)
		if err != nil {
			return err
		}
		grant, err := entities.NewRoleGrant(account.ID, roleslug.Guardian, nil, nil, nil)
		if err != nil {
			return err
		}
		session, err := entities.NewRefreshSession(account.ID, uuid.New(), "digest-"+uuid.NewString(), now.Add(30*24*time.Hour))
		if err != nil {
			return err
		}
		payload, err := json.Marshal(map[string]string{"registrationId": registrationID.String()})
		if err != nil {
			return err
		}
		record := &sharedrepos.OutboxRecord{
			ID:        uuid.New(),
			Topic:     "identity.registration_otp.requested",
			Payload:   sharedrepos.JSONField(payload),
			Headers:   sharedrepos.JSONField([]byte("{}")),
			Status:    sharedrepos.OutboxStatusPending,
			CreatedAt: now,
			UpdatedAt: now,
		}

		return uow.Execute(ctx, func(txCtx context.Context) error {
			if err := accounts.Create(txCtx, account); err != nil {
				return err
			}
			if err := grants.Create(txCtx, grant); err != nil {
				return err
			}
			if err := sessions.Create(txCtx, session); err != nil {
				return err
			}
			if err := auditRecorder.Record(txCtx, appaudit.Entry{
				ActorID:    account.ID.String(),
				Action:     "identity.registration.confirm",
				TargetType: "account",
				TargetID:   account.ID.String(),
				Detail:     map[string]any{"role": string(roleslug.Guardian)},
			}); err != nil {
				return err
			}
			return outbox.Create(txCtx, record)
		})
	}

	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results <- confirm()
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	var succeeded, failed int
	for err := range results {
		if err == nil {
			succeeded++
			continue
		}
		failed++
	}
	if succeeded != 1 || failed != 1 {
		t.Fatalf("race results = %d success / %d failure, want exactly one winner", succeeded, failed)
	}

	account, err := accounts.GetByEmail(ctx, email)
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	activeGrants, err := grants.ListActiveByAccount(ctx, account.ID)
	if err != nil {
		t.Fatalf("ListActiveByAccount: %v", err)
	}
	if len(activeGrants) != 1 {
		t.Fatalf("active grants = %d, want 1", len(activeGrants))
	}

	var sessionCount, outboxCount int64
	if err := gdb.Model(&entities.RefreshSession{}).Where("account_id = ?", account.ID).Count(&sessionCount).Error; err != nil {
		t.Fatalf("count refresh sessions: %v", err)
	}
	if sessionCount != 1 {
		t.Fatalf("refresh sessions = %d, want 1", sessionCount)
	}
	if err := gdb.Table("outbox_records").
		Where("payload->>'registrationId' = ?", registrationID.String()).
		Count(&outboxCount).Error; err != nil {
		t.Fatalf("count outbox records: %v", err)
	}
	if outboxCount != 1 {
		t.Fatalf("outbox records = %d, want 1", outboxCount)
	}

	var auditCount int64
	if err := gdb.Table("audit_log").
		Where("action = ? AND resource_id = ?", "identity.registration.confirm", account.ID).
		Count(&auditCount).Error; err != nil {
		t.Fatalf("count audit rows: %v", err)
	}
	if auditCount != 1 {
		t.Fatalf("audit rows = %d, want 1 (loser audit must roll back)", auditCount)
	}
}
