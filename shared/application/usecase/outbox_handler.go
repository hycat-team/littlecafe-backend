package usecase

import (
	"context"
	"strings"

	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
)

// OutboxHandler processes one outbox record locally instead of publishing it
// to RabbitMQ. Handlers must be idempotent because the outbox retries records
// after a crash, timeout or failed MarkPublished.
type OutboxHandler interface {
	Topic() string
	Handle(ctx context.Context, record sharedrepos.OutboxRecord) error
}

// OutboxHandlerRegistry maps a reserved internal topic to its local handler.
// Topics prefixed with "internal." are never published to RabbitMQ.
type OutboxHandlerRegistry struct {
	handlers map[string]OutboxHandler
}

// NewOutboxHandlerRegistry builds a registry. A duplicate topic replaces the
// previous handler; callers must keep topic constants unique.
func NewOutboxHandlerRegistry(handlers ...OutboxHandler) *OutboxHandlerRegistry {
	registry := &OutboxHandlerRegistry{handlers: make(map[string]OutboxHandler, len(handlers))}
	for _, handler := range handlers {
		if handler == nil {
			continue
		}
		topic := strings.TrimSpace(handler.Topic())
		if topic == "" {
			continue
		}
		registry.handlers[topic] = handler
	}
	return registry
}

// Handler returns the local handler for topic, or nil when the topic must be
// published to RabbitMQ.
func (r *OutboxHandlerRegistry) Handler(topic string) OutboxHandler {
	if r == nil || len(r.handlers) == 0 {
		return nil
	}
	return r.handlers[strings.TrimSpace(topic)]
}

// InternalTopicPrefix marks outbox commands that never leave the service.
const InternalTopicPrefix = "internal."
