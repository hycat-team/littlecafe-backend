package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// isAdmin reports whether the actor is platform-wide Admin.
func isAdmin(actor dto.Actor) bool { return actor.HasRole(roleslug.Admin) }

// canManageBranch reports whether the actor may manage a branch: Admin or
// Manager with an active grant at that branch.
func canManageBranch(actor dto.Actor, branchID uuid.UUID) bool {
	return isAdmin(actor) || actor.HasBranchRole(roleslug.Manager, branchID)
}

// canProposeOverride reports whether the actor may propose a branch price.
func canProposeOverride(actor dto.Actor, branchID uuid.UUID) bool {
	return actor.HasBranchRole(roleslug.Manager, branchID)
}

// recordAudit writes one audit entry when a recorder is configured.
func recordMenuAudit(
	ctx context.Context,
	recorder audit.Recorder,
	actorID uuid.UUID,
	action, targetType, targetID string,
	detail map[string]any,
) error {
	if recorder == nil {
		return nil
	}
	return recorder.Record(ctx, audit.Entry{
		ActorID:    actorID.String(),
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Detail:     detail,
	})
}
