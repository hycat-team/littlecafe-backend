package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
)

func TestAdminMenuItemLifecycle(t *testing.T) {
	t.Parallel()
	repo := newFakeMenuRepo()
	admin := adminActor()

	created, err := NewCreateMenuItemUseCase(repo, nil).Execute(context.Background(), admin, dto.CreateMenuItemInput{
		Name: "Latte", Price: 45000,
	})
	if err != nil || created.Status != orderconstants.MenuItemStatusDraft || !created.Available {
		t.Fatalf("create = %+v, err = %v", created, err)
	}

	published, err := NewPublishMenuItemUseCase(repo, nil).Execute(context.Background(), admin, created.ID)
	if err != nil || published.Status != orderconstants.MenuItemStatusPublished {
		t.Fatalf("publish = %+v, err = %v", published, err)
	}

	price := int64(50000)
	updated, err := NewUpdateMenuItemUseCase(repo, nil).Execute(context.Background(), admin, created.ID, dto.UpdateMenuItemInput{Price: &price})
	if err != nil || updated.Price != 50000 {
		t.Fatalf("update = %+v, err = %v", updated, err)
	}

	archived, err := NewArchiveMenuItemUseCase(repo, nil).Execute(context.Background(), admin, created.ID)
	if err != nil || archived.Status != orderconstants.MenuItemStatusArchived {
		t.Fatalf("archive = %+v, err = %v", archived, err)
	}

	if _, err := NewUpdateMenuItemUseCase(repo, nil).Execute(context.Background(), admin, created.ID, dto.UpdateMenuItemInput{Price: &price}); err == nil {
		t.Fatal("update archived item: error = nil")
	}
}

func TestMenuAdminRequiresAdmin(t *testing.T) {
	t.Parallel()
	repo := newFakeMenuRepo()
	manager := managerActor(uuid.New())
	if _, err := NewCreateMenuItemUseCase(repo, nil).Execute(context.Background(), manager, dto.CreateMenuItemInput{Name: "Latte", Price: 1}); err == nil {
		t.Fatal("manager create menu item: error = nil")
	}
}

func TestOverrideApproveSupersedeAndReject(t *testing.T) {
	t.Parallel()
	branchID, itemID := uuid.New(), uuid.New()
	repo := newFakeMenuRepo()
	item := &entities.MenuItem{Name: "Latte", Price: 45000, Status: orderconstants.MenuItemStatusPublished, Available: true}
	item.ID = itemID
	repo.items[itemID] = item
	manager := managerActor(branchID)
	admin := adminActor()
	now := time.Now()

	first, err := NewProposeOverrideUseCase(repo, nil).Execute(context.Background(), manager, dto.ProposeOverrideInput{
		MenuItemID: itemID, BranchID: branchID, Price: 40000, EffectiveAt: now.Add(time.Hour),
	})
	if err != nil || first.Status != orderconstants.OverrideStatusProposed {
		t.Fatalf("propose first = %+v, err = %v", first, err)
	}
	approved, err := NewApproveOverrideUseCase(repo, fakeUoW{}, nil).Execute(context.Background(), admin, first.ID)
	if err != nil || approved.Status != orderconstants.OverrideStatusApproved {
		t.Fatalf("approve first = %+v, err = %v", approved, err)
	}

	second, err := NewProposeOverrideUseCase(repo, nil).Execute(context.Background(), manager, dto.ProposeOverrideInput{
		MenuItemID: itemID, BranchID: branchID, Price: 35000, EffectiveAt: now.Add(2 * time.Hour),
	})
	if err != nil {
		t.Fatalf("propose second error = %v", err)
	}
	if _, err := NewApproveOverrideUseCase(repo, fakeUoW{}, nil).Execute(context.Background(), admin, second.ID); err != nil {
		t.Fatalf("approve second error = %v", err)
	}
	if firstEntity := repo.overridesByID[first.ID]; firstEntity == nil || firstEntity.Status != orderconstants.OverrideStatusSuperseded || firstEntity.SupersededAt == nil {
		t.Fatalf("first override = %+v, want SUPERSEDED", firstEntity)
	}

	if _, err := NewProposeOverrideUseCase(repo, nil).Execute(context.Background(), manager, dto.ProposeOverrideInput{
		MenuItemID: itemID, BranchID: branchID, Price: 30000, EffectiveAt: now.Add(2 * time.Hour),
	}); err == nil {
		t.Fatal("overlap/equal effectiveAt: error = nil")
	}

	third, err := NewProposeOverrideUseCase(repo, nil).Execute(context.Background(), manager, dto.ProposeOverrideInput{
		MenuItemID: itemID, BranchID: branchID, Price: 30000, EffectiveAt: now.Add(3 * time.Hour),
	})
	if err != nil {
		t.Fatalf("propose third error = %v", err)
	}
	rejected, err := NewRejectOverrideUseCase(repo, nil).Execute(context.Background(), admin, third.ID)
	if err != nil || rejected.Status != orderconstants.OverrideStatusRejected {
		t.Fatalf("reject = %+v, err = %v", rejected, err)
	}
}

func TestOverrideRequiresManagerBranch(t *testing.T) {
	t.Parallel()
	branchID, itemID := uuid.New(), uuid.New()
	repo := newFakeMenuRepo()
	item := &entities.MenuItem{Status: orderconstants.MenuItemStatusPublished}
	item.ID = itemID
	repo.items[itemID] = item

	if _, err := NewProposeOverrideUseCase(repo, nil).Execute(context.Background(), managerActor(uuid.New()), dto.ProposeOverrideInput{
		MenuItemID: itemID, BranchID: branchID, Price: 1, EffectiveAt: time.Now(),
	}); err == nil {
		t.Fatal("other-branch manager: error = nil")
	}
}

func TestCreateMenuItemHonorsExplicitUnavailable(t *testing.T) {
	t.Parallel()
	repo := newFakeMenuRepo()
	available := false
	created, err := NewCreateMenuItemUseCase(repo, nil).Execute(context.Background(), adminActor(), dto.CreateMenuItemInput{
		Name: "Latte", Price: 45000, Available: &available,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Available {
		t.Fatal("explicit available=false was ignored")
	}
}
