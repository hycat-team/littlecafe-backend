package ports

import (
	"context"
	"time"
)

// CooldownStore is a small Redis-backed rate limiter keyed by a namespaced
// string. InCooldown is a read; Start sets the expiry.
type CooldownStore interface {
	InCooldown(ctx context.Context, key string) (bool, error)
	Start(ctx context.Context, key string, ttl time.Duration) error
}
