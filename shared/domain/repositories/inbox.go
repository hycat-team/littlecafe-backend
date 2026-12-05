package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// InboxMessage is one consumed message claim. The primary key is
// (consumer, message_id); processed_at stays nil until the side effect commits.
type InboxMessage struct {
	Consumer    string     `gorm:"column:consumer;type:varchar(255);primaryKey"`
	MessageID   uuid.UUID  `gorm:"column:message_id;type:uuid;primaryKey"`
	ReceivedAt  time.Time  `gorm:"column:received_at;type:timestamptz;not null;default:now()"`
	ProcessedAt *time.Time `gorm:"column:processed_at;type:timestamptz"`
}

// TableName maps the shared inbox to the bootstrap table.
func (InboxMessage) TableName() string {
	return "inbox_messages"
}

// InboxRepository is the shared consumer dedupe port. Implementations must use
// the unit of work transaction bound to ctx.
type InboxRepository interface {
	// Claim inserts (consumer, messageID) and returns true when this caller
	// created the row. A false result means another delivery already claimed it.
	Claim(ctx context.Context, consumer string, messageID uuid.UUID) (bool, error)
	Get(ctx context.Context, consumer string, messageID uuid.UUID) (*InboxMessage, error)
	MarkProcessed(ctx context.Context, consumer string, messageID uuid.UUID, at time.Time) error
}
