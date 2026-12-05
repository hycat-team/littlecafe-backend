package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
)

func newDryRunDB(t *testing.T) (*gorm.DB, func() *auditLogRecord) {
	t.Helper()

	database, err := gorm.Open(
		postgres.New(postgres.Config{DSN: "host=localhost user=test dbname=test sslmode=disable"}),
		&gorm.Config{
			DryRun:                 true,
			DisableAutomaticPing:   true,
			SkipDefaultTransaction: true,
			Logger:                 gormlogger.Discard,
		},
	)
	if err != nil {
		t.Fatalf("open dry-run gorm: %v", err)
	}

	var captured *auditLogRecord
	err = database.Callback().Create().Before("gorm:create").Register("test:capture_audit", func(tx *gorm.DB) {
		if record, ok := tx.Statement.Dest.(*auditLogRecord); ok {
			captured = record
		}
	})
	if err != nil {
		t.Fatalf("register capture callback: %v", err)
	}

	return database, func() *auditLogRecord { return captured }
}

func TestDBRecorderRecordBuildsAuditRow(t *testing.T) {
	database, captured := newDryRunDB(t)
	recorder := NewDBRecorder(database)

	actorID := uuid.New()
	targetID := uuid.New()
	before := time.Now().UTC()

	err := recorder.Record(context.Background(), appaudit.Entry{
		ActorID:    actorID.String(),
		Action:     "identity.role.grant",
		TargetType: "account_role_grant",
		TargetID:   targetID.String(),
		Detail:     map[string]any{"role": "MANAGER", "branchId": uuid.NewString()},
	})
	if err != nil {
		t.Fatalf("Record: %v", err)
	}

	record := captured()
	if record == nil {
		t.Fatal("create callback did not capture an audit row")
	}
	if record.TableName() != "audit_log" {
		t.Fatalf("TableName = %q", record.TableName())
	}
	if record.ID.Version() != 7 {
		t.Fatalf("audit id version = %d, want UUIDv7", record.ID.Version())
	}
	if record.ActorID == nil || *record.ActorID != actorID {
		t.Fatalf("ActorID = %v, want %v", record.ActorID, actorID)
	}
	if record.ResourceID == nil || *record.ResourceID != targetID {
		t.Fatalf("ResourceID = %v, want %v", record.ResourceID, targetID)
	}
	if record.Action != "identity.role.grant" || record.ResourceType != "account_role_grant" {
		t.Fatalf("action/type = %q/%q", record.Action, record.ResourceType)
	}
	if record.OccurredAt.Before(before) || record.OccurredAt.Location() != time.UTC {
		t.Fatalf("OccurredAt = %v, want UTC now or later", record.OccurredAt)
	}

	var metadata map[string]any
	if err := json.Unmarshal(record.Metadata, &metadata); err != nil {
		t.Fatalf("metadata is not JSON: %v", err)
	}
	if metadata["role"] != "MANAGER" {
		t.Fatalf("metadata = %#v", metadata)
	}
}

func TestDBRecorderRecordAllowsAnonymousActorAndTarget(t *testing.T) {
	database, captured := newDryRunDB(t)
	recorder := NewDBRecorder(database)

	if err := recorder.Record(context.Background(), appaudit.Entry{
		Action:     "identity.account.disable",
		TargetType: "account",
	}); err != nil {
		t.Fatalf("Record: %v", err)
	}

	record := captured()
	if record == nil {
		t.Fatal("create callback did not capture an audit row")
	}
	if record.ActorID != nil || record.ResourceID != nil {
		t.Fatalf("actor/resource = %v/%v, want nil/nil", record.ActorID, record.ResourceID)
	}
	if string(record.Metadata) != "{}" {
		t.Fatalf("metadata = %q, want {}", record.Metadata)
	}
}

func TestDBRecorderRecordRejectsInvalidIDs(t *testing.T) {
	database, _ := newDryRunDB(t)
	recorder := NewDBRecorder(database)

	cases := []appaudit.Entry{
		{ActorID: "not-a-uuid", Action: "a", TargetType: "b"},
		{TargetID: "not-a-uuid", Action: "a", TargetType: "b"},
	}

	for _, entry := range cases {
		if err := recorder.Record(context.Background(), entry); err == nil {
			t.Fatalf("entry %+v must fail", entry)
		}
	}
}

func TestDBRecorderRequiresDatabase(t *testing.T) {
	if err := (*DBRecorder)(nil).Record(context.Background(), appaudit.Entry{}); err == nil {
		t.Fatal("nil recorder must fail")
	}
	if err := NewDBRecorder(nil).Record(context.Background(), appaudit.Entry{}); err == nil {
		t.Fatal("nil database must fail")
	}
}

func TestDBRecorderDeleteOlderThanIntegration(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set; skipping PostgreSQL retention integration test")
	}

	schema := fmt.Sprintf("audit_retention_%d", time.Now().UnixNano())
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
	scoped, err := gorm.Open(postgres.Open(dsn+separator+"search_path="+schema), &gorm.Config{Logger: gormlogger.Discard})
	if err != nil {
		t.Fatalf("open scoped database: %v", err)
	}
	if err := scoped.Exec(`CREATE TABLE audit_log (
		id UUID PRIMARY KEY,
		actor_id UUID,
		action VARCHAR(255) NOT NULL,
		resource_type VARCHAR(255) NOT NULL,
		resource_id UUID,
		metadata JSONB NOT NULL DEFAULT '{}',
		occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`).Error; err != nil {
		t.Fatalf("create audit_log: %v", err)
	}

	now := time.Now().UTC()
	rows := []struct {
		action string
		at     time.Time
	}{
		{action: "old-25m", at: now.AddDate(0, -25, 0)},
		{action: "old-30m", at: now.AddDate(0, -30, 0)},
		{action: "fresh", at: now},
	}
	for _, row := range rows {
		if err := scoped.Exec(
			`INSERT INTO audit_log (id, action, resource_type, metadata, occurred_at) VALUES (?, ?, 'test', '{}', ?)`,
			uuid.New(), row.action, row.at,
		).Error; err != nil {
			t.Fatalf("insert %s: %v", row.action, err)
		}
	}

	recorder := NewDBRecorder(scoped)
	cutoff := now.AddDate(0, -24, 0)
	deleted, err := recorder.DeleteOlderThan(context.Background(), cutoff, 1)
	if err != nil {
		t.Fatalf("first DeleteOlderThan: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("first batch deleted = %d, want 1", deleted)
	}
	deleted, err = recorder.DeleteOlderThan(context.Background(), cutoff, 10)
	if err != nil {
		t.Fatalf("second DeleteOlderThan: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("second batch deleted = %d, want 1", deleted)
	}
	deleted, err = recorder.DeleteOlderThan(context.Background(), cutoff, 10)
	if err != nil {
		t.Fatalf("third DeleteOlderThan: %v", err)
	}
	if deleted != 0 {
		t.Fatalf("third batch deleted = %d, want 0", deleted)
	}

	var remaining int64
	if err := scoped.Table("audit_log").Where("action = ?", "fresh").Count(&remaining).Error; err != nil {
		t.Fatalf("count fresh rows: %v", err)
	}
	if remaining != 1 {
		t.Fatalf("fresh rows = %d, want 1", remaining)
	}
}
