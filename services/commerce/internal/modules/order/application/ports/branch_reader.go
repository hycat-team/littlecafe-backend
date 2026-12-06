package ports

import (
	"context"

	"github.com/google/uuid"
)

// BranchInfo is the branch data needed by menu reads/writes.
type BranchInfo struct {
	ID     uuid.UUID
	Active bool
}

// BranchReader verifies branch existence/status through the Identity contract.
type BranchReader interface {
	GetBranch(ctx context.Context, branchID uuid.UUID) (BranchInfo, error)
}
