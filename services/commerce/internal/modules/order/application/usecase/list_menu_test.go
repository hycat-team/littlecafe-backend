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

func TestListMenuEffectivePrice(t *testing.T) {
	t.Parallel()

	branchID := uuid.New()
	publishedID, draftID, unavailableID := uuid.New(), uuid.New(), uuid.New()
	repo := newFakeMenuRepo()
	now := time.Now()
	published := &entities.MenuItem{
		Name: "Latte", Price: 100, Status: orderconstants.MenuItemStatusPublished, Available: true,
	}
	published.ID = publishedID
	published.CreatedAt = now
	repo.items[publishedID] = published
	draft := &entities.MenuItem{Name: "Draft", Price: 100, Status: orderconstants.MenuItemStatusDraft, Available: true}
	draft.ID = draftID
	repo.items[draftID] = draft
	unavailable := &entities.MenuItem{Name: "Off", Price: 100, Status: orderconstants.MenuItemStatusPublished, Available: false}
	unavailable.ID = unavailableID
	repo.items[unavailableID] = unavailable
	overrideID := uuid.New()
	repo.activeOverride = &entities.BranchMenuOverride{
		BranchID: branchID, MenuItemID: publishedID, Price: 80,
		Status: orderconstants.OverrideStatusApproved,
	}
	repo.activeOverride.ID = overrideID

	page, err := NewListMenuUseCase(repo, &fakeBranchReader{active: true}).Execute(context.Background(), dto.ListMenuInput{BranchID: branchID})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("items = %d, want 1 published available item", len(page.Items))
	}
	item := page.Items[0]
	if item.MenuItemID != publishedID || item.EffectivePrice != 80 || item.PriceSource != "OVERRIDE" {
		t.Fatalf("effective item = %+v", item)
	}
}

func TestListMenuRejectsInactiveBranchAndBadCursor(t *testing.T) {
	t.Parallel()

	uc := NewListMenuUseCase(newFakeMenuRepo(), &fakeBranchReader{active: false})
	if _, err := uc.Execute(context.Background(), dto.ListMenuInput{BranchID: uuid.New()}); err == nil {
		t.Fatal("inactive branch: error = nil")
	}

	uc = NewListMenuUseCase(newFakeMenuRepo(), &fakeBranchReader{active: true})
	if _, err := uc.Execute(context.Background(), dto.ListMenuInput{BranchID: uuid.New(), Cursor: "!!!"}); err == nil {
		t.Fatal("invalid cursor: error = nil")
	}
}

func TestListPickupSlotsPublishedOnly(t *testing.T) {
	t.Parallel()

	branchID := uuid.New()
	repo := newFakeSlotRepo()
	publishedID, draftID := uuid.New(), uuid.New()
	start := time.Now().Add(time.Hour)
	published := &entities.PickupSlot{
		BranchID: branchID, StartAt: start, EndAt: start.Add(30 * time.Minute),
		Capacity: 5, Reserved: 2, Status: orderconstants.PickupSlotStatusPublished,
	}
	published.ID = publishedID
	repo.slots[publishedID] = published
	draft := &entities.PickupSlot{
		BranchID: branchID, StartAt: start, EndAt: start.Add(30 * time.Minute),
		Capacity: 5, Status: orderconstants.PickupSlotStatusDraft,
	}
	draft.ID = draftID
	repo.slots[draftID] = draft

	page, err := NewListPickupSlotsUseCase(repo, &fakeBranchReader{active: true}).Execute(context.Background(), dto.ListPickupSlotsInput{BranchID: branchID})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != publishedID || page.Items[0].Available != 3 {
		t.Fatalf("slots = %+v", page.Items)
	}
}
