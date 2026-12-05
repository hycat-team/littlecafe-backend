package messaging

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/infrastructure/db"
)

type inboxRepository struct {
	baseDB *gorm.DB
}

// NewInboxRepository builds the shared GORM inbox repository.
func NewInboxRepository(baseDB *gorm.DB) sharedrepos.InboxRepository {
	return &inboxRepository{baseDB: baseDB}
}

func (r *inboxRepository) getDB(ctx context.Context) *gorm.DB {
	if tx := db.GetTx(ctx); tx != nil {
		return tx.WithContext(ctx)
	}
	return r.baseDB.WithContext(ctx)
}

func (r *inboxRepository) Claim(ctx context.Context, consumer string, messageID uuid.UUID) (bool, error) {
	message := &sharedrepos.InboxMessage{
		Consumer:   consumer,
		MessageID:  messageID,
		ReceivedAt: time.Now().UTC(),
	}
	result := r.getDB(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(message)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

func (r *inboxRepository) Get(ctx context.Context, consumer string, messageID uuid.UUID) (*sharedrepos.InboxMessage, error) {
	var message sharedrepos.InboxMessage
	err := r.getDB(ctx).Where("consumer = ? AND message_id = ?", consumer, messageID).First(&message).Error
	if err != nil {
		return nil, err
	}
	return &message, nil
}

func (r *inboxRepository) MarkProcessed(ctx context.Context, consumer string, messageID uuid.UUID, at time.Time) error {
	return r.getDB(ctx).
		Model(&sharedrepos.InboxMessage{}).
		Where("consumer = ? AND message_id = ?", consumer, messageID).
		Update("processed_at", at.UTC()).Error
}

var _ sharedrepos.InboxRepository = (*inboxRepository)(nil)
