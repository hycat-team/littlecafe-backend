package entities

import (
	"time"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// MenuItem is a global menu item. Branch overrides only change its price.
type MenuItem struct {
	sharedentities.AuditableEntity

	Name        string                   `gorm:"type:varchar(255);not null"`
	Price       int64                    `gorm:"not null;default:0"`
	Status      constants.MenuItemStatus `gorm:"type:varchar(16);not null"`
	Available   bool                     `gorm:"not null;default:true"`
	PublishedAt *time.Time               `gorm:"type:timestamp with time zone"`
	ArchivedAt  *time.Time               `gorm:"type:timestamp with time zone"`
}

// TableName fixes the table name for GORM.
func (MenuItem) TableName() string { return "menu_items" }
