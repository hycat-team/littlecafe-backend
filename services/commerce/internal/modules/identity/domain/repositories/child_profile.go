package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
)

// ChildProfileRepository persists child profiles. Admin-facing code must not
// expose a child read; callers reach a child only after an active guardian link
// or authorized gRPC check.
type ChildProfileRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entities.ChildProfile, error)
	Create(ctx context.Context, child *entities.ChildProfile) error
	UpdateDetails(ctx context.Context, id uuid.UUID, nickname string, dateOfBirth time.Time, gender constants.Gender) error
	ListByGuardian(ctx context.Context, guardianID uuid.UUID, page CursorPageRequest) (*CursorPageResult[*entities.ChildProfile], error)
}
