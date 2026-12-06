package adapters

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	identityrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	orderports "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
)

// BranchReaderAdapter validates branch existence/status through Identity's
// branch repository. It stays inside Commerce; no gRPC/HTTP hop is needed.
type BranchReaderAdapter struct {
	branches identityrepositories.BranchRepository
}

func NewBranchReaderAdapter(branches identityrepositories.BranchRepository) orderports.BranchReader {
	return &BranchReaderAdapter{branches: branches}
}

func (a *BranchReaderAdapter) GetBranch(ctx context.Context, branchID uuid.UUID) (orderports.BranchInfo, error) {
	branch, err := a.branches.GetByID(ctx, branchID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return orderports.BranchInfo{}, ordererrors.ErrNotFound()
		}
		return orderports.BranchInfo{}, err
	}
	if branch == nil {
		return orderports.BranchInfo{}, ordererrors.ErrNotFound()
	}
	return orderports.BranchInfo{ID: branch.ID, Active: branch.IsActive()}, nil
}
