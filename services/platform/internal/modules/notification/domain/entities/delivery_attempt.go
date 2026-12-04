package entities

import (
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// DeliveryAttempt is the outcome of one provider send for a notification. It
// stores provider identifiers only; the recipient address and rendered body
// never reach this table.
type DeliveryAttempt struct {
	sharedentities.BaseEntity

	NotificationID    uuid.UUID        `gorm:"column:notification_id;type:uuid;not null"`
	AttemptNo         int              `gorm:"column:attempt_no;type:integer;not null"`
	Provider          string           `gorm:"column:provider;type:text;not null"`
	ProviderMessageID *string          `gorm:"column:provider_message_id;type:text"`
	Status            constants.Status `gorm:"column:status;type:text;not null"`
	ErrorCode         *string          `gorm:"column:error_code;type:text"`
}

// NewDeliveryAttempt builds a delivery attempt with a UUIDv7 identifier.
func NewDeliveryAttempt(notificationID uuid.UUID, attemptNo int, provider string, status constants.Status, providerMessageID, errorCode *string) (*DeliveryAttempt, error) {
	attemptID, err := newID()
	if err != nil {
		return nil, err
	}
	return &DeliveryAttempt{
		BaseEntity:        sharedentities.BaseEntity{ID: attemptID, CreatedAt: nowUTC()},
		NotificationID:    notificationID,
		AttemptNo:         attemptNo,
		Provider:          provider,
		ProviderMessageID: providerMessageID,
		Status:            status,
		ErrorCode:         errorCode,
	}, nil
}

// TableName returns the schema-qualified table name.
func (DeliveryAttempt) TableName() string {
	return "notification.delivery_attempts"
}
