package constants

// MenuItemStatus is the lifecycle state of a global menu item.
type MenuItemStatus string

const (
	MenuItemStatusDraft     MenuItemStatus = "DRAFT"
	MenuItemStatusPublished MenuItemStatus = "PUBLISHED"
	MenuItemStatusArchived  MenuItemStatus = "ARCHIVED"
)

// IsValid reports whether the status is approved.
func (s MenuItemStatus) IsValid() bool {
	switch s {
	case MenuItemStatusDraft, MenuItemStatusPublished, MenuItemStatusArchived:
		return true
	default:
		return false
	}
}

// CanPublish reports whether the item can be published.
func (s MenuItemStatus) CanPublish() bool {
	return s == MenuItemStatusDraft || s == MenuItemStatusPublished
}

// CanArchive reports whether the item can be archived.
func (s MenuItemStatus) CanArchive() bool {
	return s == MenuItemStatusDraft || s == MenuItemStatusPublished
}

// CanUnpublish reports whether a published item can return to draft.
func (s MenuItemStatus) CanUnpublish() bool { return s == MenuItemStatusPublished }
