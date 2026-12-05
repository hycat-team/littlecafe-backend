package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/hycat-team/littlecafe-backend/shared/application/event"
	"github.com/hycat-team/littlecafe-backend/shared/config"
	shared_repos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/logger"

	"go.uber.org/zap"
)

type OutboxUseCase struct {
	outboxRepo shared_repos.OutboxRepository
	publisher  event.IRawMessagePublisher
	gaugeProbe event.IOutboxGaugeProbe
	cfg        *config.Config
	logger     logger.Interface
	handlers   *OutboxHandlerRegistry
}

func NewOutboxUseCase(
	outboxRepo shared_repos.OutboxRepository,
	publisher event.IRawMessagePublisher,
	gaugeProbe event.IOutboxGaugeProbe,
	cfg *config.Config,
	l logger.Interface,
	handlers *OutboxHandlerRegistry,
) *OutboxUseCase {
	if handlers == nil {
		handlers = NewOutboxHandlerRegistry()
	}
	return &OutboxUseCase{
		outboxRepo: outboxRepo,
		publisher:  publisher,
		gaugeProbe: gaugeProbe,
		cfg:        cfg,
		logger:     l,
		handlers:   handlers,
	}
}

// RefreshGauges cập nhật gauge outbox_pending/outbox_failed/pending age từ DB;
// queue_depth/dlq_depth được probe infra-side. Lỗi chỉ log - metrics không được
// phép giết worker.
func (uc *OutboxUseCase) RefreshGauges(ctx context.Context) {
	pending, err := uc.outboxRepo.CountPending(ctx)
	if err != nil {
		uc.logger.Warn("[OutboxUseCase] Failed to count pending outbox records", zap.Error(err))
		return
	}

	failed, err := uc.outboxRepo.CountFailed(ctx)
	if err != nil {
		uc.logger.Warn("[OutboxUseCase] Failed to count failed outbox records", zap.Error(err))
		failed = 0
	}

	pendingAge, err := uc.outboxRepo.OldestPendingAge(ctx)
	if err != nil {
		uc.logger.Warn("[OutboxUseCase] Failed to read oldest pending outbox age", zap.Error(err))
		pendingAge = 0
	}
	ageSeconds := int64(pendingAge / time.Second)
	if ageSeconds < 0 {
		ageSeconds = 0
	}

	uc.gaugeProbe.ProbeGauges(ctx, pending, failed, ageSeconds)

	if failed > 0 {
		uc.logger.Error("[OutboxUseCase] Outbox records exhausted retry or need attention",
			zap.Int64("failed", failed),
			zap.Int64("pending", pending),
		)
	}
	if ageSeconds >= 60 {
		uc.logger.Warn("[OutboxUseCase] Outbox pending age is above threshold",
			zap.Int64("pending_age_seconds", ageSeconds),
			zap.Int64("pending", pending),
		)
	}
}

func (uc *OutboxUseCase) PublishBatch(ctx context.Context, batchSize int, retryMax int, retryAfter time.Duration) (int, error) {
	records, err := uc.outboxRepo.ClaimToPublish(ctx, batchSize, retryMax, retryAfter)
	if err != nil {
		uc.logger.Error("[OutboxUseCase] Failed to claim records ready to publish", zap.Error(err))
		return 0, err
	}
	if len(records) == 0 {
		return 0, nil
	}

	// Parallel publish with bounded concurrency
	type result struct {
		published  bool
		publishErr error
	}
	results := make([]result, len(records))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 10)

	for i, record := range records {
		wg.Add(1)
		sem <- struct{}{}
		go func(index int, record shared_repos.OutboxRecord) {
			defer wg.Done()
			defer func() { <-sem }()

			if handler := uc.handlers.Handler(record.Topic); handler != nil {
				if err := uc.handleLocal(ctx, handler, record); err != nil {
					results[index] = result{publishErr: err}
					return
				}
				results[index] = result{published: true}
				return
			}

			// An internal command must never fall through to RabbitMQ.
			if strings.HasPrefix(record.Topic, InternalTopicPrefix) {
				results[index] = result{publishErr: fmt.Errorf("no local outbox handler for internal topic %q", record.Topic)}
				return
			}

			headers := map[string]any{}
			if len(record.Headers) > 0 && string(record.Headers) != "{}" {
				var h map[string]any
				if err := json.Unmarshal(record.Headers, &h); err == nil {
					for k, v := range h {
						if k == "correlationId" {
							headers["x-correlation-id"] = v
						}
						headers[k] = v
					}
				}
			}
			if err := uc.publisher.PublishDirect(ctx, record.Topic, record.Payload, headers); err != nil {
				results[index] = result{publishErr: err}
				return
			}
			results[index] = result{published: true}
		}(i, record)
	}
	wg.Wait()

	publishedCount := 0
	for i, record := range records {
		r := results[i]
		if r.publishErr != nil {
			uc.logger.Error("[OutboxUseCase] Failed to process outbox record",
				zap.String("recordId", record.ID.String()),
				zap.String("topic", record.Topic),
				zap.Error(r.publishErr),
			)
			if markErr := uc.outboxRepo.MarkFailed(ctx, record.ID, r.publishErr); markErr != nil {
				uc.logger.Error("[OutboxUseCase] Failed to mark outbox record as failed",
					zap.String("recordId", record.ID.String()),
					zap.Error(markErr),
				)
			}
			continue
		}
		if err := uc.outboxRepo.MarkPublished(ctx, record.ID); err != nil {
			uc.logger.Error("[OutboxUseCase] Failed to mark outbox record as published",
				zap.String("recordId", record.ID.String()),
				zap.Error(err),
			)
		}
		if r.published {
			publishedCount++
		}
	}

	return publishedCount, nil
}

// handleLocal isolates panics from a local outbox handler. The panic becomes a
// retryable record error, so the worker process survives and the record is
// retried by the normal outbox policy.
func (uc *OutboxUseCase) handleLocal(ctx context.Context, handler OutboxHandler, record shared_repos.OutboxRecord) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("outbox local handler panic: %v", recovered)
			uc.logger.Error("[OutboxUseCase] Local outbox handler panicked",
				zap.String("recordId", record.ID.String()),
				zap.String("topic", record.Topic),
				zap.String("panic", fmt.Sprint(recovered)),
				zap.ByteString("stack", debug.Stack()),
			)
		}
	}()
	return handler.Handle(ctx, record)
}

func (uc *OutboxUseCase) CleanupPublished(ctx context.Context, retentionDays int) (int64, error) {
	retention := time.Duration(retentionDays) * 24 * time.Hour
	since := time.Now().UTC().Add(-retention)
	deleted, err := uc.outboxRepo.DeletePublishedBefore(ctx, since)
	if err != nil {
		uc.logger.Error("[OutboxUseCase] Failed to clean up old published records",
			zap.Time("since", since),
			zap.Error(err),
		)
		return 0, err
	}
	if deleted > 0 {
		uc.logger.Info("[OutboxUseCase] Cleaned up old published records",
			zap.Int64("count", deleted),
			zap.Time("since", since),
		)
	}
	return deleted, nil
}
