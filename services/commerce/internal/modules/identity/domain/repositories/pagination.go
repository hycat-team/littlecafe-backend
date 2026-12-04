// Package repositories defines the Identity domain persistence contracts. The
// interfaces are transport- and ORM-agnostic; GORM implementations live in
// infrastructure/persistence.
package repositories

// AdminPageRequest is offset pagination for administrative tables.
type AdminPageRequest struct {
	Page  int
	Limit int
}

// CursorPageRequest is cursor pagination for client-facing lists.
type CursorPageRequest struct {
	Cursor string
	Limit  int
}

// AdminPageResult is one offset-paginated page with the total row count.
type AdminPageResult[T any] struct {
	Items      []T
	TotalItems int64
}

// CursorPageResult is one cursor-paginated page.
type CursorPageResult[T any] struct {
	Items      []T
	NextCursor string
	HasMore    bool
}
