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

// DeliveryOutcome is the provider result that must be recorded inside the
// consumer unit of work after the network call.
type DeliveryOutcome struct {
	Status    constants.Status
	AttemptNo int
	ErrorCode *string
	Err       error
}

// Deliver renders and sends one email without touching persistence. The caller
// records the outcome inside its unit of work.
func (uc *SendNotificationUseCase) Deliver(ctx context.Context, notification *entities.Notification, to string, template string, data templates.Data) DeliveryOutcome {
	if !uc.enabled {
		return DeliveryOutcome{Status: constants.StatusSkipped}
	}
	rendered, err := templates.Render(template, notification.Locale, data)
	if err != nil {
		code := "template_render"
		return DeliveryOutcome{Status: constants.StatusFailed, AttemptNo: 1, ErrorCode: &code, Err: event.PermanentError{Err: err}}
	}

	callCtx, cancel := context.WithTimeout(ctx, uc.timeout)
	defer cancel()
	sendErr := uc.sender.Send(callCtx, ports.EmailMessage{
		To:       []string{to},
		Subject:  rendered.Subject,
		HTMLBody: rendered.HTML,
		TextBody: rendered.Text,
	})
	if sendErr == nil {
		return DeliveryOutcome{Status: constants.StatusSent, AttemptNo: 1}
	}

	code := "send_failed"
	permanent := false
	var providerErr brevo.SendError
	if errors.As(sendErr, &providerErr) {
		permanent = providerErr.Permanent
	}
	if permanent {
		return DeliveryOutcome{Status: constants.StatusFailed, AttemptNo: 1, ErrorCode: &code, Err: event.PermanentError{Err: sendErr}}
	}
	return DeliveryOutcome{Status: constants.StatusFailed, AttemptNo: 1, ErrorCode: &code, Err: event.RetryableError{Err: sendErr}}
}

// Record persists the notification/delivery-attempt outcome. It is called with
// a transaction context from the consumer unit of work.
func (uc *SendNotificationUseCase) Record(ctx context.Context, notification *entities.Notification, outcome DeliveryOutcome) error {
	now := time.Now().UTC()
	if outcome.AttemptNo > 0 {
		attempt, err := entities.NewDeliveryAttempt(notification.ID, outcome.AttemptNo, "brevo", outcome.Status, nil, outcome.ErrorCode)
		if err == nil {
			_ = uc.attempts.Create(ctx, attempt)
		}
	}
	attempts := notification.Attempts + outcome.AttemptNo
	var sentAt *time.Time
	if outcome.Status == constants.StatusSent {
		sentAt = &now
	}
	if err := uc.notifications.UpdateStatus(ctx, notification.ID, outcome.Status, attempts, sentAt, outcome.ErrorCode); err != nil {
		return event.RetryableError{Err: err}
	}
	return nil
}

// Send keeps the existing use-case behavior for callers that do not need a
// separate transaction boundary.
func (uc *SendNotificationUseCase) Send(ctx context.Context, notification *entities.Notification, to string, template string, data templates.Data) error {
	outcome := uc.Deliver(ctx, notification, to, template, data)
	if err := uc.Record(ctx, notification, outcome); err != nil {
		return err
	}
	return outcome.Err
}
