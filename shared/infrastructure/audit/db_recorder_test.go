package audit

import (
	"context"
	"encoding/json"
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
