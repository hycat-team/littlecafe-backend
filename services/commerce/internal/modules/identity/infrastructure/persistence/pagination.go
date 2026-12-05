package persistence

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	sharedrepositories "github.com/hycat-team/littlecafe-backend/shared/infrastructure/repositories"
)

const (
	defaultCursorLimit = 20
	maxCursorLimit     = 100
)

// applyAdminPagination applies offset pagination for administrative tables.
func applyAdminPagination(db *gorm.DB, page domainrepositories.AdminPageRequest) *gorm.DB {
	return sharedrepositories.ApplyAdminPagination(db, page.Page, page.Limit)
}

// normalizeCursorLimit applies the client cursor defaults: 20 by default, 100
// maximum.
func normalizeCursorLimit(limit int) int {
	if limit < 1 {
		return defaultCursorLimit
	}
	if limit > maxCursorLimit {
		return maxCursorLimit
	}
	return limit
}

// applyCreatedAtCursor adds the keyset predicate for descending
// (created_at, id) order. The column names are internal constants supplied by
// the repositories, never request input.
func applyCreatedAtCursor(db *gorm.DB, cursor, createdAtColumn, idColumn string) (*gorm.DB, error) {
	if cursor == "" {
		return db, nil
	}

	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor: %w", err)
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid cursor payload")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid cursor timestamp: %w", err)
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid cursor id: %w", err)
	}

	return db.Where("("+createdAtColumn+", "+idColumn+") < (?, ?)", createdAt, id), nil
}

// nextCreatedAtCursor encodes the last row position as an opaque cursor.
func nextCreatedAtCursor(createdAt time.Time, id uuid.UUID) string {
	raw := createdAt.UTC().Format(time.RFC3339Nano) + "|" + id.String()
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// applyAccountFilters applies the administrative account search filters.
func applyAccountFilters(db *gorm.DB, filter domainrepositories.AccountFilter) *gorm.DB {
	if email := strings.TrimSpace(filter.Email); email != "" {
		db = db.Where("LOWER(identity.accounts.email) LIKE ?", "%"+strings.ToLower(email)+"%")
	}
	if filter.Status != "" {
		db = db.Where("identity.accounts.status = ?", filter.Status)
	}

	switch {
	case filter.Role != "" && filter.BranchID != nil:
		db = db.Where(
			"EXISTS (SELECT 1 FROM identity.account_role_grants AS rg WHERE rg.account_id = identity.accounts.id AND rg.revoked_at IS NULL AND rg.role_slug = ? AND rg.branch_id = ?)",
			filter.Role, *filter.BranchID,
		)
	case filter.Role != "":
		db = db.Where(
			"EXISTS (SELECT 1 FROM identity.account_role_grants AS rg WHERE rg.account_id = identity.accounts.id AND rg.revoked_at IS NULL AND rg.role_slug = ?)",
			filter.Role,
		)
	case filter.BranchID != nil:
		db = db.Where(
			"EXISTS (SELECT 1 FROM identity.account_role_grants AS rg WHERE rg.account_id = identity.accounts.id AND rg.revoked_at IS NULL AND rg.branch_id = ?)",
			*filter.BranchID,
		)
	}

	return db
}

// applyRoleGrantFilters applies the administrative role-grant list filters.
func applyRoleGrantFilters(db *gorm.DB, filter domainrepositories.RoleGrantFilter) *gorm.DB {
	if filter.AccountID != nil {
		db = db.Where("account_id = ?", *filter.AccountID)
	}
	if filter.Role != "" {
		db = db.Where("role_slug = ?", filter.Role)
	}
	if filter.BranchID != nil {
		db = db.Where("branch_id = ?", *filter.BranchID)
	}
	if filter.ActiveOnly {
		db = db.Where("revoked_at IS NULL")
	}
	return db
}

// applyAccountInviteFilters applies the administrative invite list filters.
func applyAccountInviteFilters(db *gorm.DB, filter domainrepositories.AccountInviteFilter) *gorm.DB {
	if filter.Expired {
		db = db.Where("status = ? AND expires_at <= ?", "PENDING", time.Now().UTC())
	} else if filter.Status != "" {
		db = db.Where("status = ?", filter.Status)
	}
	if filter.BranchID != nil {
		db = db.Where("branch_id = ?", *filter.BranchID)
	}
	if email := strings.TrimSpace(filter.Email); email != "" {
		db = db.Where("LOWER(email) LIKE ?", "%"+strings.ToLower(email)+"%")
	}
	return db
}
