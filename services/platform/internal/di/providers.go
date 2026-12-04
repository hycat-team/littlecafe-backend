package di

import (
	"github.com/google/wire"
	"gorm.io/gorm"

	platformconfig "github.com/hycat-team/littlecafe-backend/services/platform/internal/config"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/ports"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/infrastructure/brevo"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/infrastructure/persistence"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/logger"
)

// NotificationDeps groups the module dependencies consumed by the Identity
// notification worker. The worker itself is registered in a later phase; Wire
// builds this struct now so the graph is ready.
type NotificationDeps struct {
	Notifications    domainrepositories.NotificationRepository
	DeliveryAttempts domainrepositories.DeliveryAttemptRepository
	EmailSender      ports.EmailSender
}

// NotificationProviderSet builds the Notification module dependencies.
var NotificationProviderSet = wire.NewSet(
	newNotificationRepository,
	newDeliveryAttemptRepository,
	newNotificationEmailSender,
	NewNotificationDeps,
)

func newNotificationRepository(baseDB *gorm.DB) domainrepositories.NotificationRepository {
	return persistence.NewNotificationRepository(baseDB)
}

func newDeliveryAttemptRepository(baseDB *gorm.DB) domainrepositories.DeliveryAttemptRepository {
	return persistence.NewDeliveryAttemptRepository(baseDB)
}

func newNotificationEmailSender(cfg *platformconfig.Config, log logger.Interface) ports.EmailSender {
	return brevo.NewSender(cfg, log)
}

// NewNotificationDeps assembles the notification module dependencies.
func NewNotificationDeps(
	notifications domainrepositories.NotificationRepository,
	deliveryAttempts domainrepositories.DeliveryAttemptRepository,
	emailSender ports.EmailSender,
) *NotificationDeps {
	return &NotificationDeps{
		Notifications:    notifications,
		DeliveryAttempts: deliveryAttempts,
		EmailSender:      emailSender,
	}
}
