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

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/entities"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/repositories"
)

// TestNotificationRepositoryInvariants exercises the PostgreSQL-only
// guarantees that unit tests cannot cover: the unique message_id dedupe key,
// delivery status updates, the delivery-attempt foreign key and the
// status/created_at list queries. It runs only when TEST_DATABASE_DSN points at
// a disposable database; the Platform migrations are applied in place.
func TestNotificationRepositoryInvariants(t *testing.T) {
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
	migratePlatformTestDB(t, sqlDB)

	ctx := context.Background()
	notifications := NewNotificationRepository(gdb)
	attempts := NewDeliveryAttemptRepository(gdb)

	t.Run("message id dedupe", func(t *testing.T) {
		messageID := uuid.New()
		accountID := uuid.New()
		notification, err := entities.NewNotification(messageID, "identity.verify_email", constants.LocaleEN, nil, &accountID, nil)
		if err != nil {
			t.Fatalf("NewNotification: %v", err)
		}
		if err := notifications.Create(ctx, notification); err != nil {
			t.Fatalf("create notification: %v", err)
		}

		found, err := notifications.GetByMessageID(ctx, messageID)
		if err != nil {
			t.Fatalf("GetByMessageID: %v", err)
		}
		if found.ID != notification.ID || found.Status != constants.StatusPending ||
			found.AccountID == nil || *found.AccountID != accountID || found.Locale != constants.LocaleEN {
			t.Fatalf("GetByMessageID = %+v", found)
		}

		duplicate, _ := entities.NewNotification(messageID, "identity.verify_email", constants.LocaleVI, nil, nil, nil)
		if err := notifications.Create(ctx, duplicate); err == nil {
			t.Fatal("a second notification with the same message_id must violate the unique index")
		}
	})

	t.Run("status and attempt updates", func(t *testing.T) {
		notification, err := entities.NewNotification(uuid.New(), "identity.reset_password", constants.LocaleVI, nil, nil, nil)
		if err != nil {
			t.Fatalf("NewNotification: %v", err)
		}
		if err := notifications.Create(ctx, notification); err != nil {
			t.Fatalf("create notification: %v", err)
		}

		sentAt := time.Now().UTC().Truncate(time.Microsecond)
		if err := notifications.UpdateStatus(ctx, notification.ID, constants.StatusSent, 1, &sentAt, nil); err != nil {
			t.Fatalf("UpdateStatus SENT: %v", err)
		}
		stored, err := notifications.GetByID(ctx, notification.ID)
		if err != nil {
			t.Fatalf("GetByID after SENT: %v", err)
		}
		if stored.Status != constants.StatusSent || stored.Attempts != 1 ||
			stored.SentAt == nil || !stored.SentAt.Equal(sentAt) || stored.LastError != nil {
			t.Fatalf("stored notification after SENT = %+v", stored)
		}

		errorText := "brevo send: status 500"
		if err := notifications.UpdateStatus(ctx, notification.ID, constants.StatusFailed, 2, nil, &errorText); err != nil {
			t.Fatalf("UpdateStatus FAILED: %v", err)
		}
		stored, err = notifications.GetByID(ctx, notification.ID)
		if err != nil {
			t.Fatalf("GetByID after FAILED: %v", err)
		}
		if stored.Status != constants.StatusFailed || stored.Attempts != 2 ||
			stored.SentAt != nil || stored.LastError == nil || *stored.LastError != errorText {
			t.Fatalf("stored notification after FAILED = %+v", stored)
		}

		if err := notifications.UpdateStatus(ctx, uuid.New(), constants.StatusSkipped, 0, nil, nil); !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("UpdateStatus missing row = %v, want gorm.ErrRecordNotFound", err)
		}
	})

	t.Run("delivery attempt foreign key", func(t *testing.T) {
		notification, err := entities.NewNotification(uuid.New(), "identity.account_invite", constants.LocaleVI, nil, nil, nil)
		if err != nil {
			t.Fatalf("NewNotification: %v", err)
		}
		if err := notifications.Create(ctx, notification); err != nil {
			t.Fatalf("create notification: %v", err)
		}

		providerMessageID := "brevo-" + uuid.NewString()
		first, _ := entities.NewDeliveryAttempt(notification.ID, 1, "brevo", constants.StatusSent, &providerMessageID, nil)
		if err := attempts.Create(ctx, first); err != nil {
			t.Fatalf("create first delivery attempt: %v", err)
		}
		errorCode := "RECIPIENT_REJECTED"
		second, _ := entities.NewDeliveryAttempt(notification.ID, 2, "brevo", constants.StatusFailed, nil, &errorCode)
		if err := attempts.Create(ctx, second); err != nil {
			t.Fatalf("create second delivery attempt: %v", err)
		}

		list, err := attempts.ListByNotificationID(ctx, notification.ID)
		if err != nil {
			t.Fatalf("ListByNotificationID: %v", err)
		}
		if len(list) != 2 || list[0].AttemptNo != 1 || list[1].AttemptNo != 2 {
			t.Fatalf("delivery attempts = %+v", list)
		}
		if list[0].ProviderMessageID == nil || *list[0].ProviderMessageID != providerMessageID ||
			list[0].Status != constants.StatusSent {
			t.Fatalf("first delivery attempt = %+v", list[0])
		}
		if list[1].ErrorCode == nil || *list[1].ErrorCode != errorCode || list[1].Status != constants.StatusFailed {
			t.Fatalf("second delivery attempt = %+v", list[1])
		}

		orphan, _ := entities.NewDeliveryAttempt(uuid.New(), 1, "brevo", constants.StatusFailed, nil, nil)
		if err := attempts.Create(ctx, orphan); err == nil {
			t.Fatal("a delivery attempt for an unknown notification must violate the foreign key")
		}
	})

	t.Run("list by status and created_at", func(t *testing.T) {
		old, _ := entities.NewNotification(uuid.New(), "identity.verify_email", constants.LocaleVI, nil, nil, nil)
		old.CreatedAt = time.Now().UTC().Add(-2 * time.Hour)
		if err := notifications.Create(ctx, old); err != nil {
			t.Fatalf("create old notification: %v", err)
		}

		cutoff := time.Now().UTC().Add(-time.Hour)
		recentPending, _ := entities.NewNotification(uuid.New(), "identity.verify_email", constants.LocaleVI, nil, nil, nil)
		if err := notifications.Create(ctx, recentPending); err != nil {
			t.Fatalf("create recent pending notification: %v", err)
		}
		recentSent, _ := entities.NewNotification(uuid.New(), "identity.verify_email", constants.LocaleVI, nil, nil, nil)
		recentSent.Status = constants.StatusSent
		if err := notifications.Create(ctx, recentSent); err != nil {
			t.Fatalf("create recent sent notification: %v", err)
		}

		pending, err := notifications.List(ctx, domainrepositories.NotificationFilter{Status: constants.StatusPending}, 200)
		if err != nil {
			t.Fatalf("List PENDING: %v", err)
		}
		if !containsNotification(pending, old.ID) || !containsNotification(pending, recentPending.ID) {
			t.Fatalf("PENDING list does not contain the pending notifications: %+v", pending)
		}
		if containsNotification(pending, recentSent.ID) {
			t.Fatalf("PENDING list contains a SENT notification: %+v", pending)
		}

		before, err := notifications.List(ctx, domainrepositories.NotificationFilter{CreatedBefore: &cutoff}, 200)
		if err != nil {
			t.Fatalf("List before cutoff: %v", err)
		}
		if !containsNotification(before, old.ID) || containsNotification(before, recentPending.ID) || containsNotification(before, recentSent.ID) {
			t.Fatalf("created_before list = %+v", before)
		}

		after, err := notifications.List(ctx, domainrepositories.NotificationFilter{CreatedAfter: &cutoff}, 200)
		if err != nil {
			t.Fatalf("List after cutoff: %v", err)
		}
		if containsNotification(after, old.ID) || !containsNotification(after, recentPending.ID) || !containsNotification(after, recentSent.ID) {
			t.Fatalf("created_after list = %+v", after)
		}

		limited, err := notifications.List(ctx, domainrepositories.NotificationFilter{}, 1)
		if err != nil {
			t.Fatalf("List limited: %v", err)
		}
		if len(limited) != 1 {
			t.Fatalf("List limit = %d results, want 1", len(limited))
		}
	})
}

func containsNotification(items []*entities.Notification, id uuid.UUID) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}

func migratePlatformTestDB(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("goose.SetDialect: %v", err)
	}
	// Keep a Platform-owned version table so Commerce tests can share the DB.
	goose.SetTableName("goose_platform")
	if err := goose.Up(sqlDB, platformMigrationsDir(t)); err != nil {
		t.Fatalf("apply Platform migrations: %v", err)
	}
}

func platformMigrationsDir(t *testing.T) string {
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
			t.Fatalf("cannot find services/platform/database/migrations above %s", dir)
			return ""
		}
		dir = parent
	}
}
