package ports

import (
	"context"
	"time"
)

// AccessTokenRevoker revokes one short-lived access token until its natural
// expiry. The shared Redis implementation satisfies this port; the use case
// depends only on the narrow method it needs.
type AccessTokenRevoker interface {
	BlacklistToken(ctx context.Context, token string, expiry time.Duration) error
}
