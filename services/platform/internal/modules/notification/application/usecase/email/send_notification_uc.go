// Package email implements the notification send/delivery use case.
package email

import (
	"context"
	"errors"
	"time"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/templates"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/infrastructure/brevo"
	"github.com/hycat-team/littlecafe-backend/shared/application/event"
)

// SendNotificationUseCaseDeps is the explicit delivery dependency set.
type SendNotificationUseCaseDeps struct {
	Notifications repositories.NotificationRepository
	Attempts      repositories.DeliveryAttemptRepository
	Sender        ports.EmailSender
	Enabled       bool
	Timeout       time.Duration
}

// SendNotificationUseCase renders, sends and records one notification.
type SendNotificationUseCase struct {
	notifications repositories.NotificationRepository
	attempts      repositories.DeliveryAttemptRepository
	sender        ports.EmailSender
	enabled       bool
	timeout       time.Duration
}

// NewSendNotificationUseCase validates the dependency set.
func NewSendNotificationUseCase(deps SendNotificationUseCaseDeps) (*SendNotificationUseCase, error) {
	if deps.Notifications == nil || deps.Attempts == nil || deps.Sender == nil {
		return nil, errors.New("notification: send use case requires repositories and a sender")
	}
	timeout := deps.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &SendNotificationUseCase{
		notifications: deps.Notifications,
		attempts:      deps.Attempts,
		sender:        deps.Sender,
		enabled:       deps.Enabled,
		timeout:       timeout,
	}, nil
}

// Send delivers one notification. A disabled email channel records SKIPPED.
func (uc *SendNotificationUseCase) Send(ctx context.Context, notification *entities.Notification, to string, template string, data templates.Data) error {
	if !uc.enabled {
		return uc.record(ctx, notification, constants.StatusSkipped, 0, nil)
	}

	subject, body, err := templates.Render(template, notification.Locale, data)
	if err != nil {
		_ = uc.recordFailure(ctx, notification, "template_render")
		return event.PermanentError{Err: err}
	}

	callCtx, cancel := context.WithTimeout(ctx, uc.timeout)
	defer cancel()
	sendErr := uc.sender.Send(callCtx, ports.EmailMessage{To: []string{to}, Subject: subject, HTMLBody: body})
	if sendErr == nil {
		return uc.record(ctx, notification, constants.StatusSent, 1, nil)
	}

	code := "send_failed"
	permanent := false
	var providerErr brevo.SendError
	if errors.As(sendErr, &providerErr) {
		permanent = providerErr.Permanent
	}
	_ = uc.recordFailure(ctx, notification, code)
	if permanent {
		return event.PermanentError{Err: sendErr}
	}
	return event.RetryableError{Err: sendErr}
}

func (uc *SendNotificationUseCase) record(ctx context.Context, notification *entities.Notification, status constants.Status, attemptNo int, errorCode *string) error {
	now := time.Now().UTC()
	attempt, err := entities.NewDeliveryAttempt(notification.ID, attemptNo, "brevo", status, nil, errorCode)
	if err == nil {
		_ = uc.attempts.Create(ctx, attempt)
	}
	attempts := notification.Attempts + attemptNo
	if err := uc.notifications.UpdateStatus(ctx, notification.ID, status, attempts, &now, errorCode); err != nil {
		return event.RetryableError{Err: err}
	}
	return nil
}

func (uc *SendNotificationUseCase) recordFailure(ctx context.Context, notification *entities.Notification, code string) error {
	return uc.record(ctx, notification, constants.StatusFailed, 1, &code)
}
