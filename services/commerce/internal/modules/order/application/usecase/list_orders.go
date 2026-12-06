package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/mapper"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	shareddto "github.com/hycat-team/littlecafe-backend/shared/application/dto"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// ListOrdersUseCase returns a cursor page scoped to the actor.
type ListOrdersUseCase struct {
	orders repositories.OrderRepository
}

// NewListOrdersUseCase wires the list-orders use case.
func NewListOrdersUseCase(orders repositories.OrderRepository) *ListOrdersUseCase {
	return &ListOrdersUseCase{orders: orders}
}

// Execute applies ownership/branch scope and keyset pagination.
func (uc *ListOrdersUseCase) Execute(ctx context.Context, actor dto.Actor, input dto.ListOrdersInput) (*dto.OrderPage, error) {
	filter := repositories.OrderFilter{Limit: input.Limit}
	if input.Status != nil {
		if !input.Status.IsValid() {
			return nil, ordererrors.ErrInvalidInput("validation.oneof")
		}
		filter.Status = input.Status
	}

	switch {
	case actor.HasRole(roleslug.Staff) || actor.HasRole(roleslug.Manager):
		granted := actor.BranchIDs()
		if input.BranchID != nil {
			if !containsUUID(granted, *input.BranchID) {
				return nil, ordererrors.ErrForbidden()
			}
			filter.BranchID = input.BranchID
		} else if actor.HasRole(roleslug.Guardian) {
			// A multi-role account keeps its personal list unless it asks for a
			// specific granted branch; branch scope must never silently win.
			filter.AccountID = &actor.AccountID
		} else {
			if len(granted) == 0 {
				return nil, ordererrors.ErrForbidden()
			}
			filter.BranchIDs = granted
		}
	case actor.HasRole(roleslug.Guardian):
		filter.AccountID = &actor.AccountID
		if input.BranchID != nil {
			filter.BranchID = input.BranchID
		}
	default:
		return nil, ordererrors.ErrForbidden()
	}

	if input.Cursor != "" {
		createdAt, id, err := decodeOrderCursor(input.Cursor)
		if err != nil {
			return nil, ordererrors.ErrInvalidInput("validation.param.invalid")
		}
		filter.CursorCreatedAt = &createdAt
		filter.CursorID = &id
	}

	limit := input.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	filter.Limit = limit + 1

	orders, err := uc.orders.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	page := &dto.OrderPage{Items: mapper.ToOrderOutputs(orders), HasMore: false}
	if len(page.Items) > limit {
		page.HasMore = true
		page.Items = page.Items[:limit]
	}
	if page.HasMore && len(page.Items) > 0 {
		last := page.Items[len(page.Items)-1]
		page.NextCursor = encodeOrderCursor(last.CreatedAt, last.ID)
	}
	if page.Items == nil {
		page.Items = make([]*dto.OrderOutput, 0)
	}
	return page, nil
}

func encodeOrderCursor(createdAt time.Time, id uuid.UUID) string {
	return shareddto.EncodeCursor(createdAt.UTC().Format(time.RFC3339Nano) + "|" + id.String())
}

func decodeOrderCursor(cursor string) (time.Time, uuid.UUID, error) {
	raw, err := shareddto.DecodeCursor(cursor)
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	parts := strings.SplitN(raw, "|", 2)
	if len(parts) != 2 {
		return time.Time{}, uuid.Nil, ordererrors.ErrInvalidInput("validation.param.invalid")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	return createdAt, id, nil
}

func containsUUID(values []uuid.UUID, target uuid.UUID) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
