package mapper

import (
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
)

// ToMenuItemOutput maps a menu item entity to its admin read model.
func ToMenuItemOutput(item *entities.MenuItem) *dto.MenuItemOutput {
	if item == nil {
		return nil
	}
	return &dto.MenuItemOutput{
		ID:          item.ID,
		Name:        item.Name,
		Price:       item.Price,
		Status:      item.Status,
		Available:   item.Available,
		PublishedAt: item.PublishedAt,
		ArchivedAt:  item.ArchivedAt,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}

// ToMenuItemOutputs maps menu items.
func ToMenuItemOutputs(items []*entities.MenuItem) []*dto.MenuItemOutput {
	out := make([]*dto.MenuItemOutput, 0, len(items))
	for _, item := range items {
		out = append(out, ToMenuItemOutput(item))
	}
	return out
}

// ToOverrideOutput maps an override entity to its read model.
func ToOverrideOutput(override *entities.BranchMenuOverride) *dto.OverrideOutput {
	if override == nil {
		return nil
	}
	return &dto.OverrideOutput{
		ID:           override.ID,
		MenuItemID:   override.MenuItemID,
		BranchID:     override.BranchID,
		Price:        override.Price,
		EffectiveAt:  override.EffectiveAt,
		Status:       override.Status,
		ProposedBy:   override.ProposedBy,
		ApprovedBy:   override.ApprovedBy,
		ApprovedAt:   override.ApprovedAt,
		SupersededAt: override.SupersededAt,
		CreatedAt:    override.CreatedAt,
		UpdatedAt:    override.UpdatedAt,
	}
}

// ToOverrideOutputs maps overrides.
func ToOverrideOutputs(overrides []*entities.BranchMenuOverride) []*dto.OverrideOutput {
	out := make([]*dto.OverrideOutput, 0, len(overrides))
	for _, override := range overrides {
		out = append(out, ToOverrideOutput(override))
	}
	return out
}

// ToPickupSlotOutput maps a pickup slot entity to its read model.
func ToPickupSlotOutput(slot *entities.PickupSlot) *dto.PickupSlotOutput {
	if slot == nil {
		return nil
	}
	return &dto.PickupSlotOutput{
		ID:        slot.ID,
		BranchID:  slot.BranchID,
		StartAt:   slot.StartAt,
		EndAt:     slot.EndAt,
		Capacity:  slot.Capacity,
		Reserved:  slot.Reserved,
		Available: slot.Capacity - slot.Reserved,
		Status:    slot.Status,
		CreatedAt: slot.CreatedAt,
		UpdatedAt: slot.UpdatedAt,
	}
}

// ToPickupSlotOutputs maps pickup slots.
func ToPickupSlotOutputs(slots []*entities.PickupSlot) []*dto.PickupSlotOutput {
	out := make([]*dto.PickupSlotOutput, 0, len(slots))
	for _, slot := range slots {
		out = append(out, ToPickupSlotOutput(slot))
	}
	return out
}
