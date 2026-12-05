package ports

import (
	"context"

	"github.com/google/uuid"
)

// ContactClient resolves recipient addresses through the Identity read service.
// The address is PII and must never be logged or persisted by Notification.
type ContactClient interface {
	GetAccountContact(ctx context.Context, accountID uuid.UUID) (string, error)
	GetAccountInviteContact(ctx context.Context, inviteID uuid.UUID) (string, error)
	GetRegistrationContact(ctx context.Context, registrationID uuid.UUID) (string, error)
	GetAccountDisplayName(ctx context.Context, accountID uuid.UUID) (string, error)
	GetBranchName(ctx context.Context, branchID uuid.UUID) (string, error)
}
