package usecase

import (
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// canViewOrder applies ownership + branch scope for order reads.
func canViewOrder(actor dto.Actor, order *entities.Order) bool {
	if order == nil {
		return false
	}
	if order.AccountID != nil && *order.AccountID == actor.AccountID {
		return true
	}
	return actor.HasBranchRole(roleslug.Staff, order.BranchID) ||
		actor.HasBranchRole(roleslug.Manager, order.BranchID)
}

// canOperateBranch reports whether the actor has a Staff/Manager grant at the
// exact branch.
func canOperateBranch(actor dto.Actor, branchID uuid.UUID) bool {
	return actor.HasBranchRole(roleslug.Staff, branchID) ||
		actor.HasBranchRole(roleslug.Manager, branchID)
}
