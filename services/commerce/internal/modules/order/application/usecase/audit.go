package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
)

// recordAudit writes one audit entry when a recorder is configured. A nil
// recorder is allowed in unit tests that do not exercise audit.
func recordAudit(
	ctx context.Context,
	recorder audit.Recorder,
	actorID uuid.UUID,
	action string,
	targetID string,
	detail map[string]any,
) error {
	if recorder == nil {
		return nil
	}
	return recorder.Record(ctx, audit.Entry{
		ActorID:    actorID.String(),
		Action:     action,
		TargetType: "order",
		TargetID:   targetID,
		Detail:     detail,
	})
}
