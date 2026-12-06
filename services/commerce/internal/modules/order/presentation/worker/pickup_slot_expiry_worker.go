package worker

import (
	"context"
	"time"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	baseworker "github.com/hycat-team/littlecafe-backend/shared/presentation/worker"
)

const (
	defaultExpiryInterval = time.Minute
	defaultExpiryBatch    = 100
)

// PickupSlotExpiryWorker releases HELD pickup-slot reservations after their TTL.
type PickupSlotExpiryWorker struct {
	*baseworker.BaseWorker
	slots    repositories.PickupSlotRepository
	interval time.Duration
	batch    int
}

// NewPickupSlotExpiryWorker builds the expiry worker.
func NewPickupSlotExpiryWorker(slots repositories.PickupSlotRepository) *PickupSlotExpiryWorker {
	return &PickupSlotExpiryWorker{
		BaseWorker: baseworker.NewBaseWorker("pickup-slot-expiry"),
		slots:      slots,
		interval:   defaultExpiryInterval,
		batch:      defaultExpiryBatch,
	}
}

// Start starts the worker loop. Wiring into bootstrap.Workers is part of the
// DI/integration task and is blocked until the worker group is extended.
func (w *PickupSlotExpiryWorker) Start(ctx context.Context) {
	w.BaseWorker.Start(ctx)
	go w.loop(w.Context())
}

func (w *PickupSlotExpiryWorker) loop(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = w.slots.ExpireHeld(ctx, time.Now(), w.batch)
		}
	}
}
