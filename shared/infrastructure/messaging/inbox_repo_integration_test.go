package messaging

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	shareddb "github.com/hycat-team/littlecafe-backend/shared/infrastructure/db"
)

func TestInboxRepositoryClaimMarkProcessedIntegration(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set; skipping PostgreSQL inbox integration test")
	}

	schema := fmt.Sprintf("inbox_test_%d", time.Now().UnixNano())
	admin, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: gormlogger.Discard})
	if err != nil {
		t.Fatalf("open admin database: %v", err)
	}
	if err := admin.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatalf("create test schema: %v", err)
	}
	t.Cleanup(func() {
		_ = admin.Exec("DROP SCHEMA " + schema + " CASCADE").Error
		sqlDB, dbErr := admin.DB()
		if dbErr == nil {
			_ = sqlDB.Close()
		}
	})

	separator := " "
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		separator = "&"
		if !strings.Contains(dsn, "?") {
			separator = "?"
		}
	}
	gdb, err := gorm.Open(postgres.Open(dsn+separator+"search_path="+schema), &gorm.Config{Logger: gormlogger.Discard})
	if err != nil {
		t.Fatalf("open scoped database: %v", err)
	}
	if err := gdb.Exec(`CREATE TABLE inbox_messages (
		consumer VARCHAR(255) NOT NULL,
		message_id UUID NOT NULL,
		received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		processed_at TIMESTAMPTZ,
		PRIMARY KEY (consumer, message_id)
	)`).Error; err != nil {
		t.Fatalf("create inbox_messages: %v", err)
	}

	ctx := context.Background()
	repo := NewInboxRepository(gdb)
	consumer := "platform.notification.identity"
	messageID := uuid.New()

	claimed, err := repo.Claim(ctx, consumer, messageID)
	if err != nil || !claimed {
		t.Fatalf("first Claim = %v/%v, want true/nil", claimed, err)
	}
	claimed, err = repo.Claim(ctx, consumer, messageID)
	if err != nil || claimed {
		t.Fatalf("duplicate Claim = %v/%v, want false/nil", claimed, err)
	}

	message, err := repo.Get(ctx, consumer, messageID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if message.ProcessedAt != nil {
		t.Fatalf("ProcessedAt = %v, want nil", message.ProcessedAt)
	}

	processedAt := time.Now().UTC().Truncate(time.Microsecond)
	if err := repo.MarkProcessed(ctx, consumer, messageID, processedAt); err != nil {
		t.Fatalf("MarkProcessed: %v", err)
	}
	message, err = repo.Get(ctx, consumer, messageID)
	if err != nil {
		t.Fatalf("Get processed: %v", err)
	}
	if message.ProcessedAt == nil || !message.ProcessedAt.Equal(processedAt) {
		t.Fatalf("ProcessedAt = %v, want %v", message.ProcessedAt, processedAt)
	}

	// A rolled-back claim must free the message for the next delivery.
	rolledBackID := uuid.New()
	uow := shareddb.NewGormUnitOfWork(gdb)
	err = uow.Execute(ctx, func(txCtx context.Context) error {
		if _, claimErr := repo.Claim(txCtx, consumer, rolledBackID); claimErr != nil {
			return claimErr
		}
		return errors.New("force rollback")
	})
	if err == nil {
		t.Fatal("unit of work rollback must return an error")
	}
	claimed, err = repo.Claim(ctx, consumer, rolledBackID)
	if err != nil || !claimed {
		t.Fatalf("Claim after rollback = %v/%v, want true/nil", claimed, err)
	}
}
