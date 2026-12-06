package persistence

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/infrastructure/db"
)

// PickupSlotRepositoryImpl is the GORM implementation of PickupSlotRepository.
type PickupSlotRepositoryImpl struct {
	baseDB *gorm.DB
}

// NewPickupSlotRepository builds a pickup slot repository.
func NewPickupSlotRepository(baseDB *gorm.DB) *PickupSlotRepositoryImpl {
	return &PickupSlotRepositoryImpl{baseDB: baseDB}
}

func (r *PickupSlotRepositoryImpl) getDB(ctx context.Context) *gorm.DB {
	if tx := db.GetTx(ctx); tx != nil {
		return tx.WithContext(ctx)
	}
	return r.baseDB.WithContext(ctx)
}

func (r *PickupSlotRepositoryImpl) withTx(ctx context.Context, fn func(tx *gorm.DB) error) error {
	if tx := db.GetTx(ctx); tx != nil {
		return fn(tx.WithContext(ctx))
	}
	return r.baseDB.WithContext(ctx).Transaction(fn)
}

func (r *PickupSlotRepositoryImpl) GetSlotByID(ctx context.Context, id uuid.UUID) (*entities.PickupSlot, error) {
	var slot entities.PickupSlot
	if err := r.getDB(ctx).Where("id = ?", id).First(&slot).Error; err != nil {
		return nil, err
	}
	return &slot, nil
}

func (r *PickupSlotRepositoryImpl) ListSlots(ctx context.Context, filter repositories.PickupSlotFilter) ([]*entities.PickupSlot, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	query := r.getDB(ctx)
	if filter.BranchID != nil {
		query = query.Where("branch_id = ?", *filter.BranchID)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.From != nil {
		query = query.Where("start_at >= ?", *filter.From)
	}
	if filter.To != nil {
		query = query.Where("start_at < ?", *filter.To)
	}
	slots := make([]*entities.PickupSlot, 0)
	if err := query.Order("start_at ASC, id ASC").Limit(limit).Find(&slots).Error; err != nil {
		return nil, err
	}
	return slots, nil
}

func (r *PickupSlotRepositoryImpl) CreateSlot(ctx context.Context, slot *entities.PickupSlot) error {
	return r.getDB(ctx).Create(slot).Error
}

func (r *PickupSlotRepositoryImpl) UpdateSlot(ctx context.Context, slot *entities.PickupSlot) error {
	return r.getDB(ctx).Save(slot).Error
}

func (r *PickupSlotRepositoryImpl) Reserve(
	ctx context.Context,
	slotID, orderID uuid.UUID,
	expiresAt time.Time,
) (*entities.PickupSlotReservation, error) {
	var reservation *entities.PickupSlotReservation
	err := r.withTx(ctx, func(tx *gorm.DB) error {
		var existing entities.PickupSlotReservation
		err := tx.Where("order_id = ? AND status IN ?", orderID, []constants.ReservationStatus{
			constants.ReservationStatusHeld, constants.ReservationStatusConfirmed,
		}).First(&existing).Error
		if err == nil {
			reservation = &existing
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		result := tx.Model(&entities.PickupSlot{}).
			Where("id = ? AND status = ? AND reserved < capacity", slotID, constants.PickupSlotStatusPublished).
			UpdateColumn("reserved", gorm.Expr("reserved + 1"))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return repositories.ErrSlotFull
		}

		id, idErr := uuid.NewV7()
		if idErr != nil {
			return idErr
		}
		created := &entities.PickupSlotReservation{
			SlotID:    slotID,
			OrderID:   orderID,
			Status:    constants.ReservationStatusHeld,
			ExpiresAt: expiresAt,
		}
		created.ID = id
		if err := tx.Create(created).Error; err != nil {
			return err
		}
		reservation = created
		return nil
	})
	return reservation, err
}

func (r *PickupSlotRepositoryImpl) Release(ctx context.Context, orderID uuid.UUID) error {
	return r.withTx(ctx, func(tx *gorm.DB) error {
		var reservation entities.PickupSlotReservation
		err := tx.Where("order_id = ? AND status IN ?", orderID, []constants.ReservationStatus{
			constants.ReservationStatusHeld, constants.ReservationStatusConfirmed,
		}).First(&reservation).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		now := time.Now()
		if err := tx.Model(&reservation).Updates(map[string]any{
			"status":      constants.ReservationStatusReleased,
			"released_at": now,
		}).Error; err != nil {
			return err
		}
		return tx.Model(&entities.PickupSlot{}).
			Where("id = ? AND reserved > 0", reservation.SlotID).
			UpdateColumn("reserved", gorm.Expr("reserved - 1")).Error
	})
}

func (r *PickupSlotRepositoryImpl) GetReservationByOrder(ctx context.Context, orderID uuid.UUID) (*entities.PickupSlotReservation, error) {
	var reservation entities.PickupSlotReservation
	err := r.getDB(ctx).Where("order_id = ? AND status IN ?", orderID, []constants.ReservationStatus{
		constants.ReservationStatusHeld, constants.ReservationStatusConfirmed,
	}).First(&reservation).Error
	if err != nil {
		return nil, err
	}
	return &reservation, nil
}

func (r *PickupSlotRepositoryImpl) ExpireHeld(ctx context.Context, now time.Time, limit int) (int, error) {
	if limit <= 0 {
		limit = 100
	}
	expired := 0
	err := r.withTx(ctx, func(tx *gorm.DB) error {
		var reservations []*entities.PickupSlotReservation
		if err := tx.Where("status = ? AND expires_at <= ?", constants.ReservationStatusHeld, now).
			Order("expires_at ASC").Limit(limit).Find(&reservations).Error; err != nil {
			return err
		}
		for _, reservation := range reservations {
			result := tx.Model(&entities.PickupSlotReservation{}).
				Where("id = ? AND status = ?", reservation.ID, constants.ReservationStatusHeld).
				Updates(map[string]any{
					"status":      constants.ReservationStatusExpired,
					"released_at": now,
				})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				continue
			}
			if err := tx.Model(&entities.PickupSlot{}).
				Where("id = ? AND reserved > 0", reservation.SlotID).
				UpdateColumn("reserved", gorm.Expr("reserved - 1")).Error; err != nil {
				return err
			}
			expired++
		}
		return nil
	})
	return expired, err
}

var _ repositories.PickupSlotRepository = (*PickupSlotRepositoryImpl)(nil)
