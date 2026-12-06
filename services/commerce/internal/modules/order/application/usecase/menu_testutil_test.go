package usecase

import (
	"context"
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

type fakeMenuRepo struct {
	items          map[uuid.UUID]*entities.MenuItem
	overrides      []*entities.BranchMenuOverride
	overridesByID  map[uuid.UUID]*entities.BranchMenuOverride
	activeOverride *entities.BranchMenuOverride
	getErr         error
}

func newFakeMenuRepo() *fakeMenuRepo {
	return &fakeMenuRepo{
		items:         make(map[uuid.UUID]*entities.MenuItem),
		overridesByID: make(map[uuid.UUID]*entities.BranchMenuOverride),
	}
}

func (r *fakeMenuRepo) GetItemByID(_ context.Context, id uuid.UUID) (*entities.MenuItem, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	item, ok := r.items[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return item, nil
}

func (r *fakeMenuRepo) ListItems(_ context.Context, filter repositories.MenuFilter) ([]*entities.MenuItem, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	out := make([]*entities.MenuItem, 0)
	for _, item := range r.items {
		if filter.Status != nil && item.Status != *filter.Status {
			continue
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

func (r *fakeMenuRepo) CreateItem(_ context.Context, item *entities.MenuItem) error {
	r.items[item.ID] = item
	return nil
}

func (r *fakeMenuRepo) UpdateItem(_ context.Context, item *entities.MenuItem) error {
	r.items[item.ID] = item
	return nil
}

func (r *fakeMenuRepo) ListOverrides(_ context.Context, menuItemID, branchID uuid.UUID) ([]*entities.BranchMenuOverride, error) {
	out := make([]*entities.BranchMenuOverride, 0)
	for _, override := range r.overrides {
		if override.MenuItemID == menuItemID && override.BranchID == branchID {
			out = append(out, override)
		}
	}
	return out, nil
}

func (r *fakeMenuRepo) GetOverrideByID(_ context.Context, id uuid.UUID) (*entities.BranchMenuOverride, error) {
	override, ok := r.overridesByID[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return override, nil
}

func (r *fakeMenuRepo) CreateOverride(_ context.Context, override *entities.BranchMenuOverride) error {
	r.overrides = append(r.overrides, override)
	r.overridesByID[override.ID] = override
	return nil
}

func (r *fakeMenuRepo) UpdateOverride(_ context.Context, override *entities.BranchMenuOverride) error {
	r.overridesByID[override.ID] = override
	return nil
}

func (r *fakeMenuRepo) GetActiveOverride(_ context.Context, menuItemID, branchID uuid.UUID, at time.Time) (*entities.BranchMenuOverride, error) {
	if r.activeOverride != nil {
		return r.activeOverride, nil
	}
	var latest *entities.BranchMenuOverride
	for _, override := range r.overrides {
		if override.MenuItemID != menuItemID || override.BranchID != branchID {
			continue
		}
		if override.Status != orderconstants.OverrideStatusApproved || override.EffectiveAt.After(at) {
			continue
		}
		if latest == nil || override.EffectiveAt.After(latest.EffectiveAt) {
			latest = override
		}
	}
	if latest == nil {
		return nil, gorm.ErrRecordNotFound
	}
	return latest, nil
}

type fakeSlotRepo struct {
	slots        map[uuid.UUID]*entities.PickupSlot
	reservations map[uuid.UUID]*entities.PickupSlotReservation
}

func newFakeSlotRepo() *fakeSlotRepo {
	return &fakeSlotRepo{
		slots:        make(map[uuid.UUID]*entities.PickupSlot),
		reservations: make(map[uuid.UUID]*entities.PickupSlotReservation),
	}
}

func (r *fakeSlotRepo) GetSlotByID(_ context.Context, id uuid.UUID) (*entities.PickupSlot, error) {
	slot, ok := r.slots[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return slot, nil
}

func (r *fakeSlotRepo) ListSlots(_ context.Context, filter repositories.PickupSlotFilter) ([]*entities.PickupSlot, error) {
	out := make([]*entities.PickupSlot, 0)
	for _, slot := range r.slots {
		if filter.BranchID != nil && slot.BranchID != *filter.BranchID {
			continue
		}
		if filter.Status != nil && slot.Status != *filter.Status {
			continue
		}
		out = append(out, slot)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartAt.Before(out[j].StartAt) })
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

func (r *fakeSlotRepo) CreateSlot(_ context.Context, slot *entities.PickupSlot) error {
	r.slots[slot.ID] = slot
	return nil
}

func (r *fakeSlotRepo) UpdateSlot(_ context.Context, slot *entities.PickupSlot) error {
	r.slots[slot.ID] = slot
	return nil
}

func (r *fakeSlotRepo) Reserve(_ context.Context, slotID, orderID uuid.UUID, expiresAt time.Time) (*entities.PickupSlotReservation, error) {
	if existing, ok := r.reservations[orderID]; ok {
		return existing, nil
	}
	slot, ok := r.slots[slotID]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	if slot.Reserved >= slot.Capacity {
		return nil, repositories.ErrSlotFull
	}
	slot.Reserved++
	id, _ := uuid.NewV7()
	reservation := &entities.PickupSlotReservation{
		SlotID: slotID, OrderID: orderID,
		Status: orderconstants.ReservationStatusHeld, ExpiresAt: expiresAt,
	}
	reservation.ID = id
	r.reservations[orderID] = reservation
	return reservation, nil
}

func (r *fakeSlotRepo) Release(_ context.Context, orderID uuid.UUID) error {
	reservation, ok := r.reservations[orderID]
	if !ok {
		return nil
	}
	reservation.Status = orderconstants.ReservationStatusReleased
	if slot, ok := r.slots[reservation.SlotID]; ok && slot.Reserved > 0 {
		slot.Reserved--
	}
	return nil
}

func (r *fakeSlotRepo) GetReservationByOrder(_ context.Context, orderID uuid.UUID) (*entities.PickupSlotReservation, error) {
	reservation, ok := r.reservations[orderID]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return reservation, nil
}

func (r *fakeSlotRepo) ExpireHeld(_ context.Context, now time.Time, limit int) (int, error) {
	expired := 0
	for orderID, reservation := range r.reservations {
		if reservation.Status != orderconstants.ReservationStatusHeld || reservation.ExpiresAt.After(now) {
			continue
		}
		reservation.Status = orderconstants.ReservationStatusExpired
		if slot, ok := r.slots[reservation.SlotID]; ok && slot.Reserved > 0 {
			slot.Reserved--
		}
		delete(r.reservations, orderID)
		expired++
		if limit > 0 && expired >= limit {
			break
		}
	}
	return expired, nil
}

type fakeBranchReader struct {
	active bool
	err    error
}

func (r *fakeBranchReader) GetBranch(context.Context, uuid.UUID) (ports.BranchInfo, error) {
	return ports.BranchInfo{Active: r.active}, r.err
}

type fakeAudit struct {
	entries []audit.Entry
	err     error
}

func (a *fakeAudit) Record(_ context.Context, entry audit.Entry) error {
	a.entries = append(a.entries, entry)
	return a.err
}

type fakeUoW struct{}

func (fakeUoW) Execute(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func adminActor() dto.Actor {
	return dto.Actor{AccountID: uuid.New(), Grants: []dto.RoleGrant{{Role: roleslug.Admin}}}
}

func managerActor(branchID uuid.UUID) dto.Actor {
	return dto.Actor{AccountID: uuid.New(), Grants: []dto.RoleGrant{{Role: roleslug.Manager, BranchID: &branchID}}}
}
