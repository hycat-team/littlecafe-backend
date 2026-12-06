package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
)

func TestPickupSlotCapacityAndReservation(t *testing.T) {
	t.Parallel()
	branchID := uuid.New()
	manager := managerActor(branchID)
	repo := newFakeSlotRepo()
	now := time.Now()

	created, err := NewCreatePickupSlotUseCase(repo, nil).Execute(context.Background(), manager, dto.CreatePickupSlotInput{
		BranchID: branchID, StartAt: now.Add(time.Hour), EndAt: now.Add(2 * time.Hour), Capacity: 2,
	})
	if err != nil || created.Capacity != 2 {
		t.Fatalf("create slot = %+v, err = %v", created, err)
	}
	published, err := NewPublishPickupSlotUseCase(repo, nil).Execute(context.Background(), manager, created.ID)
	if err != nil || published.Status != orderconstants.PickupSlotStatusPublished {
		t.Fatalf("publish slot = %+v, err = %v", published, err)
	}

	reserve := NewReservePickupSlotUseCase(repo, nil)
	order1, order2, order3 := uuid.New(), uuid.New(), uuid.New()
	first, err := reserve.Execute(context.Background(), dto.ReservePickupSlotInput{SlotID: created.ID, OrderID: order1})
	if err != nil || first.Status != orderconstants.ReservationStatusHeld {
		t.Fatalf("reserve 1 = %+v, err = %v", first, err)
	}
	if _, err := reserve.Execute(context.Background(), dto.ReservePickupSlotInput{SlotID: created.ID, OrderID: order2}); err != nil {
		t.Fatalf("reserve 2 error = %v", err)
	}
	if _, err := reserve.Execute(context.Background(), dto.ReservePickupSlotInput{SlotID: created.ID, OrderID: order3}); err == nil {
		t.Fatal("reserve over capacity: error = nil")
	}

	zero := 0
	if _, err := NewUpdatePickupSlotUseCase(repo, nil).Execute(context.Background(), manager, created.ID, dto.UpdatePickupSlotInput{Capacity: &zero}); err == nil {
		t.Fatal("capacity below reserved: error = nil")
	}

	if err := NewReleasePickupSlotUseCase(repo, nil).Execute(context.Background(), dto.ReleasePickupSlotInput{OrderID: order1}); err != nil {
		t.Fatalf("release error = %v", err)
	}
	if _, err := reserve.Execute(context.Background(), dto.ReservePickupSlotInput{SlotID: created.ID, OrderID: order3}); err != nil {
		t.Fatalf("reserve after release error = %v", err)
	}

	archived, err := NewArchivePickupSlotUseCase(repo, nil).Execute(context.Background(), manager, created.ID)
	if err != nil || archived.Status != orderconstants.PickupSlotStatusArchived {
		t.Fatalf("archive = %+v, err = %v", archived, err)
	}
}

func TestPickupSlotRequiresBranchManager(t *testing.T) {
	t.Parallel()
	repo := newFakeSlotRepo()
	now := time.Now()
	if _, err := NewCreatePickupSlotUseCase(repo, nil).Execute(context.Background(), managerActor(uuid.New()), dto.CreatePickupSlotInput{
		BranchID: uuid.New(), StartAt: now, EndAt: now.Add(time.Hour), Capacity: 1,
	}); err == nil {
		t.Fatal("other-branch manager: error = nil")
	}
}
