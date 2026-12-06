package entities

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// Notification is one email requested by an Identity event. The message_id
// mirrors the event envelope messageId and is the dedupe key. No email address,
// OTP, reset token or invite token is stored here.
type Notification struct {
	sharedentities.BaseEntity

	MessageID      uuid.UUID         `gorm:"column:message_id;type:uuid;not null"`
	RegistrationID *uuid.UUID        `gorm:"column:registration_id;type:uuid"`
	AccountID      *uuid.UUID        `gorm:"column:account_id;type:uuid"`
	InviteID       *uuid.UUID        `gorm:"column:invite_id;type:uuid"`
	Channel        constants.Channel `gorm:"column:channel;type:text;not null"`
	Template       string            `gorm:"column:template;type:text;not null"`
	Locale         constants.Locale  `gorm:"column:locale;type:text;not null"`
	Status         constants.Status  `gorm:"column:status;type:text;not null"`
	Attempts       int               `gorm:"column:attempts;type:integer;not null;default:0"`
	LastError      *string           `gorm:"column:last_error;type:text"`
	SentAt         *time.Time        `gorm:"column:sent_at;type:timestamptz"`
}

// NewNotification builds a PENDING EMAIL notification with a UUIDv7 identifier.
// Exactly one of registrationID, accountID and inviteID is expected to be set
// by the caller; the event contract decides which contact lookup the consumer
// uses.
func NewNotification(messageID uuid.UUID, template string, locale constants.Locale, registrationID, accountID, inviteID *uuid.UUID) (*Notification, error) {
	notificationID, err := newID()
	if err != nil {
		return nil, err
	}
	return &Notification{
		BaseEntity:     sharedentities.BaseEntity{ID: notificationID, CreatedAt: nowUTC()},
		MessageID:      messageID,
		RegistrationID: registrationID,
		AccountID:      accountID,
		InviteID:       inviteID,
		Channel:        constants.ChannelEmail,
		Template:       template,
		Locale:         locale,
		Status:         constants.StatusPending,
	}, nil
}

// TableName returns the schema-qualified table name.
func (Notification) TableName() string {
	return "notification.notifications"
}

// IsPending reports whether the notification still needs a delivery attempt.
func (n Notification) IsPending() bool {
	return n.Status == constants.StatusPending
}
