package audit

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/infrastructure/db"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/id"
)

// auditLogRecord maps one audit entry to the bootstrap `audit_log` table.
type auditLogRecord struct {
	ID           uuid.UUID              `gorm:"column:id;type:uuid;primaryKey"`
	ActorID      *uuid.UUID             `gorm:"column:actor_id;type:uuid"`
	Action       string                 `gorm:"column:action;type:varchar(255);not null"`
	ResourceType string                 `gorm:"column:resource_type;type:varchar(255);not null"`
	ResourceID   *uuid.UUID             `gorm:"column:resource_id;type:uuid"`
	Metadata     repositories.JSONField `gorm:"column:metadata;type:jsonb;not null;default:'{}'"`
	OccurredAt   time.Time              `gorm:"column:occurred_at;type:timestamptz;not null;default:now()"`
}

func (auditLogRecord) TableName() string {
	return "audit_log"
}

// DBRecorder persists audit entries in the service-owned audit_log table. It is
// transaction-aware: when a unit of work is active on the context, the audit row
// commits or rolls back with the business mutation.
type DBRecorder struct {
	baseDB *gorm.DB
}

// NewDBRecorder builds the GORM-backed audit recorder.
func NewDBRecorder(baseDB *gorm.DB) *DBRecorder {
	return &DBRecorder{baseDB: baseDB}
}

// Record inserts one audit entry. IDs are UUIDv7; empty actor/target IDs map to
// NULL. Detail is stored as jsonb metadata and MUST NOT contain PII or
// credentials (FR-052).
func (r *DBRecorder) Record(ctx context.Context, entry appaudit.Entry) error {
	if r == nil || r.baseDB == nil {
		return errors.New("audit: database is not configured")
	}

	record, err := newAuditLogRecord(entry)
	if err != nil {
		return err
	}

	return r.getDB(ctx).Create(record).Error
}

func (r *DBRecorder) getDB(ctx context.Context) *gorm.DB {
	if tx := db.GetTx(ctx); tx != nil {
		return tx.WithContext(ctx)
	}
	return r.baseDB.WithContext(ctx)
}

func newAuditLogRecord(entry appaudit.Entry) (*auditLogRecord, error) {
	recordID, err := id.New()
	if err != nil {
		return nil, err
	}

	actorID, err := optionalUUID(entry.ActorID)
	if err != nil {
		return nil, err
	}
	resourceID, err := optionalUUID(entry.TargetID)
	if err != nil {
		return nil, err
	}

	metadata := entry.Detail
	if metadata == nil {
		metadata = map[string]any{}
	}
	rawMetadata, err := json.Marshal(metadata)
	if err != nil {
		return nil, err
	}

	return &auditLogRecord{
		ID:           recordID,
		ActorID:      actorID,
		Action:       entry.Action,
		ResourceType: entry.TargetType,
		ResourceID:   resourceID,
		Metadata:     repositories.JSONField(rawMetadata),
		OccurredAt:   time.Now().UTC(),
	}, nil
}

func optionalUUID(value string) (*uuid.UUID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(value)
	if err != nil {
		return nil, err
	}
	if parsed == uuid.Nil {
		return nil, nil
	}
	return &parsed, nil
}

var _ appaudit.Recorder = (*DBRecorder)(nil)

// DeleteOlderThan removes at most batchSize audit rows older than cutoff. The
// retention worker calls it repeatedly until a short batch is returned.
func (r *DBRecorder) DeleteOlderThan(ctx context.Context, cutoff time.Time, batchSize int) (int64, error) {
	if r == nil || r.baseDB == nil {
		return 0, errors.New("audit: database is not configured")
	}
	if batchSize <= 0 {
		batchSize = 500
	}
	result := r.getDB(ctx).Exec(
		`DELETE FROM audit_log
		 WHERE id IN (
			SELECT id FROM audit_log
			WHERE occurred_at < ?
			ORDER BY occurred_at ASC
			LIMIT ?
		 )`,
		cutoff.UTC(), batchSize,
	)
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

var _ appaudit.RetentionStore = (*DBRecorder)(nil)
