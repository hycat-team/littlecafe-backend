package worker

import (
	"context"
	"time"

	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/config"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/logger"

	"go.uber.org/zap"
)

// AuditRetentionWorker deletes audit rows older than the configured retention
// window in bounded batches. It is shared so every service that owns an
// audit_log table can reuse the same implementation.
type AuditRetentionWorker struct {
	*BaseWorker

	store audit.RetentionStore
	cfg   config.AdminConfig
	log   logger.Interface
}

// NewAuditRetentionWorker builds the retention worker.
func NewAuditRetentionWorker(store audit.RetentionStore, cfg *config.Config, log logger.Interface) *AuditRetentionWorker {
	return &AuditRetentionWorker{
		BaseWorker: NewBaseWorker("audit-retention"),
		store:      store,
		cfg:        cfg.Admin,
		log:        log,
	}
}

// Start launches the retention loop.
func (w *AuditRetentionWorker) Start(ctx context.Context) {
	w.BaseWorker.Start(ctx)
	go w.loop(w.Context())
}

// Stop is inherited from BaseWorker.
func (w *AuditRetentionWorker) loop(ctx context.Context) {
	interval := time.Duration(w.cfg.AuditCleanupIntervalMinutes) * time.Minute
	if interval <= 0 {
		interval = time.Hour
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	w.RunOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.RunOnce(ctx)
		}
	}
}

// RunOnce executes one retention pass; exposed for tests and diagnostics.
func (w *AuditRetentionWorker) RunOnce(ctx context.Context) {
	cutoff := time.Now().UTC().AddDate(0, -w.cfg.AuditRetentionMonths, 0)
	batch := w.cfg.AuditCleanupBatchSize
	if batch <= 0 {
		batch = 500
	}
	var total int64
	for {
		deleted, err := w.store.DeleteOlderThan(ctx, cutoff, batch)
		if err != nil {
			w.log.Error("audit retention cleanup failed", zap.Error(err))
			return
		}
		total += deleted
		if deleted < int64(batch) {
			break
		}
	}
	w.log.Info("audit retention cleanup finished",
		zap.Time("cutoff", cutoff),
		zap.Int64("deleted", total),
	)
}
