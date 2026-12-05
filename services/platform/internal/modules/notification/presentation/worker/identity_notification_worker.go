// Package worker consumes Identity email events and drives the notification
// use case. It resolves PII through IdentityReadService and never logs it.
package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	platformconfig "github.com/hycat-team/littlecafe-backend/services/platform/internal/config"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/templates"
	emailuc "github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/usecase/email"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/event"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/logger"
)

const (
	eventRegistrationOTP  = "identity.registration_otp.requested"
	eventPasswordResetOTP = "identity.password_reset_otp.requested"
	eventGoogleUnlinkOTP  = "identity.google_unlink_otp.requested"
	eventAccountInvite    = "identity.account_invite.created"
)

type envelope struct {
	MessageID    uuid.UUID       `json:"messageId"`
	EventType    string          `json:"eventType"`
	EventVersion int             `json:"eventVersion"`
	OccurredAt   time.Time       `json:"occurredAt"`
	Locale       string          `json:"locale"`
	Payload      json.RawMessage `json:"payload"`
}

type otpPayload struct {
	RegistrationID uuid.UUID `json:"registrationId"`
	AccountID      uuid.UUID `json:"accountId"`
	OTP            string    `json:"otp"`
	ExpiresAt      time.Time `json:"expiresAt"`
}

type invitePayload struct {
	InviteID  uuid.UUID `json:"inviteId"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// IdentityNotificationWorker owns the Identity queues consumer.
// Consumer is the narrow registration surface the worker needs.
type Consumer interface {
	RegisterTypedHandler(queue string, handler func(ctx context.Context, msg event.Message) error, opts event.ConsumerOpts) error
}

type IdentityNotificationWorker struct {
	cfg           *platformconfig.Config
	log           logger.Interface
	notifications repositories.NotificationRepository
	contacts      ports.ContactClient
	send          *emailuc.SendNotificationUseCase
}

// NewIdentityNotificationWorker registers the typed consumer.
func NewIdentityNotificationWorker(
	cfg *platformconfig.Config,
	log logger.Interface,
	consumer Consumer,
	notifications repositories.NotificationRepository,
	contacts ports.ContactClient,
	send *emailuc.SendNotificationUseCase,
) (*IdentityNotificationWorker, error) {
	w := &IdentityNotificationWorker{cfg: cfg, log: log, notifications: notifications, contacts: contacts, send: send}
	if err := consumer.RegisterTypedHandler(cfg.Notification.IdentityQueue, w.handle, event.ConsumerOpts{}); err != nil {
		return nil, fmt.Errorf("register identity notification consumer: %w", err)
	}
	return w, nil
}

// Name implements bootstrap.ModuleWorker.
func (w *IdentityNotificationWorker) Name() string { return "identity-notification" }

func (w *IdentityNotificationWorker) handle(ctx context.Context, msg event.Message) error {
	var env envelope
	if err := json.Unmarshal(msg.Body, &env); err != nil {
		return event.PermanentError{Err: err}
	}
	if env.MessageID == uuid.Nil || strings.TrimSpace(env.EventType) == "" {
		return event.PermanentError{Err: errors.New("notification: invalid envelope")}
	}
	existing, err := w.notifications.GetByMessageID(ctx, env.MessageID)
	if err != nil && existing != nil {
		return event.RetryableError{Err: err}
	}

	locale := constants.LocaleVI
	if constants.Locale(strings.ToLower(env.Locale)) == constants.LocaleEN {
		locale = constants.LocaleEN
	}
	notification, template, contactID, data, err := w.build(env, locale)
	if err != nil {
		return event.PermanentError{Err: err}
	}

	if existing != nil {
		if existing.Status == constants.StatusSent || existing.Status == constants.StatusSkipped {
			return nil
		}
		notification = existing
	} else if err := w.notifications.Create(ctx, notification); err != nil {
		// A unique message_id race means another consumer already persisted it.
		if raced, getErr := w.notifications.GetByMessageID(ctx, env.MessageID); getErr == nil && raced != nil {
			return nil
		}
		return event.RetryableError{Err: err}
	}

	to, err := w.resolveContact(ctx, contactID, template)
	if err != nil {
		return err
	}
	return w.send.Send(ctx, notification, to, template, data)
}

func (w *IdentityNotificationWorker) build(env envelope, locale constants.Locale) (*entities.Notification, string, uuid.UUID, templates.Data, error) {
	switch env.EventType {
	case eventRegistrationOTP:
		var payload otpPayload
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return nil, "", uuid.Nil, templates.Data{}, err
		}
		notification, err := entities.NewNotification(env.MessageID, templates.RegistrationOtp, locale, &payload.RegistrationID, nil, nil)
		return notification, templates.RegistrationOtp, payload.RegistrationID, templates.Data{OTP: payload.OTP, ExpiresAt: payload.ExpiresAt}, err
	case eventPasswordResetOTP:
		var payload otpPayload
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return nil, "", uuid.Nil, templates.Data{}, err
		}
		notification, err := entities.NewNotification(env.MessageID, templates.ForgotPasswordOtp, locale, nil, &payload.AccountID, nil)
		return notification, templates.ForgotPasswordOtp, payload.AccountID, templates.Data{OTP: payload.OTP, ExpiresAt: payload.ExpiresAt}, err
	case eventGoogleUnlinkOTP:
		var payload otpPayload
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return nil, "", uuid.Nil, templates.Data{}, err
		}
		notification, err := entities.NewNotification(env.MessageID, templates.GoogleUnlinkOtp, locale, nil, &payload.AccountID, nil)
		return notification, templates.GoogleUnlinkOtp, payload.AccountID, templates.Data{OTP: payload.OTP, ExpiresAt: payload.ExpiresAt}, err
	case eventAccountInvite:
		var payload invitePayload
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return nil, "", uuid.Nil, templates.Data{}, err
		}
		notification, err := entities.NewNotification(env.MessageID, templates.AccountInvite, locale, nil, nil, &payload.InviteID)
		return notification, templates.AccountInvite, payload.InviteID, templates.Data{
			ExpiresAt: payload.ExpiresAt,
			InviteURL: w.inviteURL(payload.Token),
		}, err
	default:
		return nil, "", uuid.Nil, templates.Data{}, fmt.Errorf("notification: unknown event %q", env.EventType)
	}
}

func (w *IdentityNotificationWorker) inviteURL(token string) string {
	base := strings.TrimRight(w.cfg.Notification.WebBaseURL, "/")
	path := w.cfg.Notification.AcceptInvitePath
	if path == "" {
		path = "/accept-invite"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return base + path + "?token=" + url.QueryEscape(token)
}

func (w *IdentityNotificationWorker) resolveContact(ctx context.Context, id uuid.UUID, template string) (string, error) {
	var email string
	var err error
	switch template {
	case templates.AccountInvite:
		email, err = w.contacts.GetAccountInviteContact(ctx, id)
	case templates.RegistrationOtp:
		email, err = w.contacts.GetRegistrationContact(ctx, id)
	default:
		email, err = w.contacts.GetAccountContact(ctx, id)
	}
	if err == nil {
		return email, nil
	}
	if status.Code(err) == codes.NotFound || status.Code(err) == codes.InvalidArgument {
		return "", event.PermanentError{Err: err}
	}
	return "", event.RetryableError{Err: err}
}
