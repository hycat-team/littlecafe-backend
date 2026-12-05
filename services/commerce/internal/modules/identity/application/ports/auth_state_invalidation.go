package ports

import (
	"context"

	"github.com/google/uuid"
)

// AuthStateInvalidationTopic is a local outbox command. It must never be
// published to RabbitMQ; the shared outbox handler intercepts it.
const AuthStateInvalidationTopic = "internal.identity.auth_state.invalidate"

// AuthStateInvalidator enqueues a durable cache invalidation in the caller's
// transaction. The outbox worker performs the actual DEL after commit.
type AuthStateInvalidator interface {
	Invalidate(ctx context.Context, accountID uuid.UUID) error
}
