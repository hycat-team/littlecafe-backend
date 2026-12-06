package worker

import (
	"context"
	"testing"
	"time"

	"github.com/hycat-team/littlecafe-backend/shared/config"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/logger"
)

type fakeRetentionStore struct {
	calls   int
	cutoff  time.Time
	deleted []int64
}

func (f *fakeRetentionStore) DeleteOlderThan(_ context.Context, cutoff time.Time, _ int) (int64, error) {
	f.calls++
	f.cutoff = cutoff
	if len(f.deleted) == 0 {
		return 0, nil
	}
	n := f.deleted[0]
	f.deleted = f.deleted[1:]
	return n, nil
}

func TestAuditRetentionWorkerRunOnce(t *testing.T) {
	store := &fakeRetentionStore{deleted: []int64{2, 0}}
	cfg := &config.Config{}
	cfg.Admin.AuditRetentionMonths = 24
	cfg.Admin.AuditCleanupBatchSize = 2
	worker := NewAuditRetentionWorker(store, cfg, logger.New("test", "", "error", false))

	before := time.Now().UTC().AddDate(0, -24, 0)
	worker.RunOnce(context.Background())

	if store.calls != 2 {
		t.Fatalf("retention calls = %d, want 2", store.calls)
	}
	if store.cutoff.Before(before.Add(-time.Minute)) || store.cutoff.After(time.Now().UTC()) {
		t.Fatalf("cutoff = %v", store.cutoff)
	}
}

type failingRetentionStore struct{}

func (failingRetentionStore) DeleteOlderThan(context.Context, time.Time, int) (int64, error) {
	return 0, context.Canceled
}

func TestAuditRetentionWorkerStopsOnStoreError(t *testing.T) {
	cfg := &config.Config{}
	cfg.Admin.AuditRetentionMonths = 24
	worker := NewAuditRetentionWorker(failingRetentionStore{}, cfg, logger.New("test", "", "error", false))
	worker.RunOnce(context.Background())
}

type signalingRetentionStore struct {
	calls chan struct{}
}

func (s *signalingRetentionStore) DeleteOlderThan(context.Context, time.Time, int) (int64, error) {
	select {
	case s.calls <- struct{}{}:
	default:
	}
	return 0, nil
}

func TestAuditRetentionWorkerStartAndStop(t *testing.T) {
	store := &signalingRetentionStore{calls: make(chan struct{}, 1)}
	cfg := &config.Config{}
	cfg.Admin.AuditRetentionMonths = 24
	cfg.Admin.AuditCleanupIntervalMinutes = 60
	cfg.Admin.AuditCleanupBatchSize = 10
	worker := NewAuditRetentionWorker(store, cfg, logger.New("test", "", "error", false))

	worker.Start(context.Background())
	select {
	case <-store.calls:
	case <-time.After(2 * time.Second):
		t.Fatal("retention worker did not run after Start")
	}
	worker.Stop()
}
