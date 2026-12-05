package audit

import (
	"context"
	"time"
)

// RetentionStore deletes audit rows older than a cutoff in bounded batches.
// Implementations must use the shared unit of work / database helper.
type RetentionStore interface {
	DeleteOlderThan(ctx context.Context, cutoff time.Time, batchSize int) (int64, error)
}
