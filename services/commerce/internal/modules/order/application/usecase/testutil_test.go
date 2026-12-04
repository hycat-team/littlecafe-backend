package usecase

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

type fakeOrderRepo struct {
	orders map[uuid.UUID]*entities.Order
}

func newFakeOrderRepo() *fakeOrderRepo {
	return &fakeOrderRepo{orders: make(map[uuid.UUID]*entities.Order)}
}

func (r *fakeOrderRepo) GetByID(_ context.Context, id uuid.UUID) (*entities.Order, error) {
	order, ok := r.orders[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return order, nil
}

func (r *fakeOrderRepo) GetByIDs(_ context.Context, ids []uuid.UUID) ([]*entities.Order, error) {
	out := make([]*entities.Order, 0, len(ids))
	for _, id := range ids {
		if order, ok := r.orders[id]; ok {
			out = append(out, order)
		}
	}
	return out, nil
}

func (r *fakeOrderRepo) GetAll(context.Context) ([]*entities.Order, error) {
	out := make([]*entities.Order, 0, len(r.orders))
	for _, order := range r.orders {
		out = append(out, order)
	}
	return out, nil
}

func (r *fakeOrderRepo) Create(_ context.Context, entity *entities.Order) error {
	r.orders[entity.ID] = entity
	return nil
}

func (r *fakeOrderRepo) Update(_ context.Context, entity *entities.Order) error {
	r.orders[entity.ID] = entity
	return nil
}

func (r *fakeOrderRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(r.orders, id)
	return nil
}

func (r *fakeOrderRepo) BatchUpdate(_ context.Context, entities []*entities.Order) error {
	for _, entity := range entities {
		r.orders[entity.ID] = entity
	}
	return nil
}

func (r *fakeOrderRepo) BatchUpdateMap(context.Context, []uuid.UUID, map[string]any) error {
	return nil
}

func (r *fakeOrderRepo) List(_ context.Context, filter repositories.OrderFilter) ([]*entities.Order, error) {
	out := make([]*entities.Order, 0)
	for _, order := range r.orders {
		if filter.AccountID != nil && (order.AccountID == nil || *order.AccountID != *filter.AccountID) {
			continue
		}
		if filter.BranchID != nil && order.BranchID != *filter.BranchID {
			continue
		}
		if len(filter.BranchIDs) > 0 {
			matched := false
			for _, id := range filter.BranchIDs {
				if order.BranchID == id {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		if filter.Status != nil && order.Status != *filter.Status {
			continue
		}
		out = append(out, order)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID.String() > out[j].ID.String()
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

func (r *fakeOrderRepo) UpdateStatusIfCurrent(
	_ context.Context,
	id uuid.UUID,
	from orderconstants.OrderStatus,
	to orderconstants.OrderStatus,
	fields map[string]any,
) (bool, error) {
	order, ok := r.orders[id]
	if !ok || order.Status != from {
		return false, nil
	}
	order.Status = to
	for key, value := range fields {
		switch key {
		case "cancelled_at":
			if t, ok := value.(time.Time); ok {
				order.CancelledAt = &t
			}
		case "refund_requested_at":
			if t, ok := value.(time.Time); ok {
				order.RefundRequestedAt = &t
			}
		case "paid_at":
			if t, ok := value.(time.Time); ok {
				order.PaidAt = &t
			}
		case "payment_method":
			if method, ok := value.(orderconstants.PaymentMethod); ok {
				order.PaymentMethod = &method
			}
		case "payment_reference":
			if ref, ok := value.(string); ok {
				order.PaymentReference = &ref
			}
		}
	}
	return true, nil
}

type fakeUoW struct{}

func (fakeUoW) Execute(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type fakeMenu struct {
	items      map[uuid.UUID]ports.EffectiveMenuItem
	slots      map[uuid.UUID]ports.PickupSlotInfo
	getErr     error
	slotErr    error
	reserveErr error
	released   []uuid.UUID
}

func (m *fakeMenu) GetEffectiveMenu(_ context.Context, _ uuid.UUID, ids []uuid.UUID) ([]ports.EffectiveMenuItem, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	out := make([]ports.EffectiveMenuItem, 0, len(ids))
	for _, id := range ids {
		out = append(out, m.items[id])
	}
	return out, nil
}

func (m *fakeMenu) GetPickupSlot(_ context.Context, slotID uuid.UUID) (ports.PickupSlotInfo, error) {
	if m.slotErr != nil {
		return ports.PickupSlotInfo{}, m.slotErr
	}
	slot, ok := m.slots[slotID]
	if !ok {
		return ports.PickupSlotInfo{}, gorm.ErrRecordNotFound
	}
	return slot, nil
}

func (m *fakeMenu) ReservePickupSlot(_ context.Context, slotID, orderID uuid.UUID, _ time.Duration) (uuid.UUID, error) {
	if m.reserveErr != nil {
		return uuid.Nil, m.reserveErr
	}
	slot, ok := m.slots[slotID]
	if !ok {
		return uuid.Nil, gorm.ErrRecordNotFound
	}
	if slot.Reserved >= slot.Capacity {
		return uuid.Nil, errors.New("pickup slot full")
	}
	slot.Reserved++
	m.slots[slotID] = slot
	return uuid.New(), nil
}

func (m *fakeMenu) ReleasePickupSlot(_ context.Context, orderID uuid.UUID) error {
	m.released = append(m.released, orderID)
	return nil
}

type fakeRefund struct {
	called bool
	err    error
}

func (r *fakeRefund) RequestRefund(context.Context, ports.RefundRequest) (string, error) {
	r.called = true
	if r.err != nil {
		return "", r.err
	}
	return "refund-ref", nil
}

type fakeAssignment struct {
	assigned bool
	err      error
}

func (a *fakeAssignment) IsAssigned(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return a.assigned, a.err
}

type fakeAudit struct {
	entries []audit.Entry
	err     error
}

func (a *fakeAudit) Record(_ context.Context, entry audit.Entry) error {
	a.entries = append(a.entries, entry)
	return a.err
}

func guardianActor(accountID uuid.UUID) dto.Actor {
	return dto.Actor{AccountID: accountID, Grants: []dto.RoleGrant{{Role: roleslug.Guardian}}}
}

func branchActor(accountID, branchID uuid.UUID, role roleslug.RoleSlug) dto.Actor {
	return dto.Actor{
		AccountID: accountID,
		Grants:    []dto.RoleGrant{{Role: role, BranchID: &branchID}},
	}
}
