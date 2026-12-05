package contract

import (
	"context"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
)

// BranchSummary is the minimal branch data another module may hold.
type BranchSummary struct {
	ID     uuid.UUID
	Code   string
	Name   string
	Status constants.BranchStatus
}

// BranchReader is the in-process read contract for sibling modules.
type BranchReader interface {
	GetBranchSummary(ctx context.Context, branchID uuid.UUID) (*BranchSummary, error)
}

type branchReader struct {
	branches repositories.BranchRepository
}

// NewBranchReader builds the in-process branch reader.
func NewBranchReader(branches repositories.BranchRepository) BranchReader {
	return &branchReader{branches: branches}
}

func (r *branchReader) GetBranchSummary(ctx context.Context, branchID uuid.UUID) (*BranchSummary, error) {
	branch, err := r.branches.GetByID(ctx, branchID)
	if err != nil || branch == nil {
		return nil, err
	}
	return &BranchSummary{ID: branch.ID, Code: branch.Code, Name: branch.Name, Status: branch.Status}, nil
}
