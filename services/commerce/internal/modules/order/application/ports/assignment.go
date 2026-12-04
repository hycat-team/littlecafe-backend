package ports

import (
	"context"

	"github.com/google/uuid"
)

// AssignmentChecker verifies that a staff account may operate at a branch.
type AssignmentChecker interface {
	IsAssigned(ctx context.Context, accountID, branchID uuid.UUID) (bool, error)
}
