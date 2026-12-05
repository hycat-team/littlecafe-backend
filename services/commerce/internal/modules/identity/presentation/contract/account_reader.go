// Package contract exposes the minimal in-process Identity read surface used by
// sibling modules (Order/Wallet). Cross-service callers use the gRPC contract.
package contract

import (
	"context"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
)

// AccountSummary is the minimal account data another module may hold.
type AccountSummary struct {
	ID          uuid.UUID
	DisplayName string
	Status      constants.AccountStatus
}

// AccountReader is the in-process read contract for sibling modules.
type AccountReader interface {
	GetAccountSummary(ctx context.Context, accountID uuid.UUID) (*AccountSummary, error)
}

type accountReader struct {
	accounts repositories.AccountRepository
}

// NewAccountReader builds the in-process account reader.
func NewAccountReader(accounts repositories.AccountRepository) AccountReader {
	return &accountReader{accounts: accounts}
}

func (r *accountReader) GetAccountSummary(ctx context.Context, accountID uuid.UUID) (*AccountSummary, error) {
	account, err := r.accounts.GetByID(ctx, accountID)
	if err != nil || account == nil {
		return nil, err
	}
	return &AccountSummary{ID: account.ID, DisplayName: account.DisplayName, Status: account.Status}, nil
}
