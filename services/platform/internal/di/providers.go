package di

import (
	"time"

	"github.com/google/wire"
	"gorm.io/gorm"

	platformconfig "github.com/hycat-team/littlecafe-backend/services/platform/internal/config"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/ports"
	emailuc "github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/usecase/email"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/infrastructure/brevo"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/infrastructure/emailtemplate"
	contactgrpc "github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/infrastructure/grpc"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/infrastructure/persistence"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/presentation/worker"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	sharedmessaging "github.com/hycat-team/littlecafe-backend/shared/infrastructure/messaging"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/logger"
)

// NotificationDeps groups the module dependencies consumed by the Identity
// notification worker. The worker itself is registered in a later phase; Wire
// builds this struct now so the graph is ready.
type NotificationDeps struct {
	Notifications    domainrepositories.NotificationRepository
	DeliveryAttempts domainrepositories.DeliveryAttemptRepository
	EmailSender      ports.EmailSender
	Contacts         ports.ContactClient
	SendUseCase      *emailuc.SendNotificationUseCase
}

// NotificationProviderSet builds the Notification module dependencies.
var NotificationProviderSet = wire.NewSet(
	newNotificationRepository,
	newDeliveryAttemptRepository,
	newNotificationEmailSender,
	newNotificationEmailRenderer,
	newIdentityContactClient,
	newSendNotificationUseCase,
	newIdentityNotificationWorker,
	NewNotificationDeps,
)

func newIdentityContactClient(cfg *platformconfig.Config) ports.ContactClient {
	return contactgrpc.NewIdentityContactClient(
		cfg.Notification.IdentityGRPCAddress,
		time.Duration(cfg.Notification.IdentityGRPCTimeoutSeconds)*time.Second,
	)
}

func newSendNotificationUseCase(
	cfg *platformconfig.Config,
	notifications domainrepositories.NotificationRepository,
	deliveryAttempts domainrepositories.DeliveryAttemptRepository,
	emailSender ports.EmailSender,
	emailRenderer ports.EmailRenderer,
) (*emailuc.SendNotificationUseCase, error) {
	return emailuc.NewSendNotificationUseCase(emailuc.SendNotificationUseCaseDeps{
		Notifications: notifications,
		Attempts:      deliveryAttempts,
		Sender:        emailSender,
		Renderer:      emailRenderer,
		Enabled:       cfg.Email.Enabled,
		Timeout:       time.Duration(cfg.Notification.EmailSendTimeoutSeconds) * time.Second,
	})
}

func newNotificationRepository(baseDB *gorm.DB) domainrepositories.NotificationRepository {
	return persistence.NewNotificationRepository(baseDB)
}

func newDeliveryAttemptRepository(baseDB *gorm.DB) domainrepositories.DeliveryAttemptRepository {
	return persistence.NewDeliveryAttemptRepository(baseDB)
}

func newNotificationEmailSender(cfg *platformconfig.Config, log logger.Interface) ports.EmailSender {
	return brevo.NewSender(cfg, log)
}

func newNotificationEmailRenderer() ports.EmailRenderer {
	return emailtemplate.New()
}

// NewNotificationDeps assembles the notification module dependencies.
func NewNotificationDeps(
	notifications domainrepositories.NotificationRepository,
	deliveryAttempts domainrepositories.DeliveryAttemptRepository,
	emailSender ports.EmailSender,
	contacts ports.ContactClient,
	sendUseCase *emailuc.SendNotificationUseCase,
) *NotificationDeps {
	return &NotificationDeps{
		Notifications:    notifications,
		DeliveryAttempts: deliveryAttempts,
		EmailSender:      emailSender,
		Contacts:         contacts,
		SendUseCase:      sendUseCase,
	}
}

// newIdentityNotificationWorker builds the consumer. Wire resolves the shared
// RabbitMQ client and registers the typed handler as a construction side
// effect.
func newIdentityNotificationWorker(
	cfg *platformconfig.Config,
	log logger.Interface,
	consumer *sharedmessaging.RabbitMQClient,
	deps *NotificationDeps,
	uow sharedrepos.IUnitOfWork,
	inbox sharedrepos.InboxRepository,
) (*worker.IdentityNotificationWorker, error) {
	return worker.NewIdentityNotificationWorker(cfg, log, consumer, deps.Notifications, deps.Contacts, deps.SendUseCase, uow, inbox)
}
