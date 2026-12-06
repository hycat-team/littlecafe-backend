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
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	platformconfig "github.com/hycat-team/littlecafe-backend/services/platform/internal/config"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/ports"
	emailuc "github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/usecase/email"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/event"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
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
	Role      string    `json:"role"`
	BranchID  uuid.UUID `json:"branchId"`
	InvitedBy uuid.UUID `json:"invitedBy"`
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
	uow           sharedrepos.IUnitOfWork
	inbox         sharedrepos.InboxRepository
}

// NewIdentityNotificationWorker registers the typed consumer.
func NewIdentityNotificationWorker(
	cfg *platformconfig.Config,
	log logger.Interface,
	consumer Consumer,
	notifications repositories.NotificationRepository,
	contacts ports.ContactClient,
	send *emailuc.SendNotificationUseCase,
	uow sharedrepos.IUnitOfWork,
	inbox sharedrepos.InboxRepository,
) (*IdentityNotificationWorker, error) {
	if uow == nil || inbox == nil {
		return nil, errors.New("register identity notification consumer: unit of work and inbox are required")
	}
	w := &IdentityNotificationWorker{
		cfg:           cfg,
		log:           log,
		notifications: notifications,
		contacts:      contacts,
		send:          send,
		uow:           uow,
		inbox:         inbox,
	}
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
	notification, template, contactID, data, err := w.build(ctx, env, locale)
	if err != nil {
		return event.PermanentError{Err: err}
	}

	if existing != nil && (existing.Status == constants.StatusSent || existing.Status == constants.StatusSkipped) {
		return w.markProcessed(ctx, env.MessageID)
	}

	queue := w.cfg.Notification.IdentityQueue
	var claimed bool
	err = w.uow.Execute(ctx, func(txCtx context.Context) error {
		var claimErr error
		claimed, claimErr = w.inbox.Claim(txCtx, queue, env.MessageID)
		if claimErr != nil {
			return claimErr
		}
		if !claimed || existing != nil {
			return nil
		}
		return w.notifications.Create(txCtx, notification)
	})
	if err != nil {
		return event.RetryableError{Err: err}
	}

	if !claimed {
		inboxMessage, getErr := w.inbox.Get(ctx, queue, env.MessageID)
		if getErr != nil {
			return event.RetryableError{Err: getErr}
		}
		if inboxMessage.ProcessedAt != nil {
			return nil
		}
		if existing == nil {
			// The claim and notification create commit together. Re-read in
			// case another delivery committed between our first lookup and the
			// claim attempt; without this, a crash after commit and before send
			// could be acknowledged by the duplicate delivery.
			current, getErr := w.notifications.GetByMessageID(ctx, env.MessageID)
			if getErr != nil {
				return event.RetryableError{Err: getErr}
			}
			if current == nil {
				return nil
			}
			if current.Status == constants.StatusSent || current.Status == constants.StatusSkipped {
				return w.markProcessed(ctx, env.MessageID)
			}
			existing = current
		}
		notification = existing
	} else if existing != nil {
		notification = existing
	}

	to, err := w.resolveContact(ctx, contactID, template)
	if err != nil {
		return err
	}
	outcome := w.send.Deliver(ctx, notification, to, template, data)

	recordErr := w.uow.Execute(ctx, func(txCtx context.Context) error {
		if err := w.send.Record(txCtx, notification, outcome); err != nil {
			return err
		}
		var permanent event.PermanentError
		if outcome.Err == nil || errors.As(outcome.Err, &permanent) {
			return w.inbox.MarkProcessed(txCtx, queue, env.MessageID, time.Now().UTC())
		}
		return nil
	})
	if recordErr != nil {
		return event.RetryableError{Err: recordErr}
	}
	return outcome.Err
}

func (w *IdentityNotificationWorker) markProcessed(ctx context.Context, messageID uuid.UUID) error {
	queue := w.cfg.Notification.IdentityQueue
	return w.uow.Execute(ctx, func(txCtx context.Context) error {
		return w.inbox.MarkProcessed(txCtx, queue, messageID, time.Now().UTC())
	})
}

func (w *IdentityNotificationWorker) build(ctx context.Context, env envelope, locale constants.Locale) (*entities.Notification, string, uuid.UUID, ports.EmailTemplateData, error) {
	switch env.EventType {
	case eventRegistrationOTP:
		var payload otpPayload
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return nil, "", uuid.Nil, ports.EmailTemplateData{}, err
		}
		notification, err := entities.NewNotification(env.MessageID, constants.TemplateRegistrationOTP, locale, &payload.RegistrationID, nil, nil)
		return notification, constants.TemplateRegistrationOTP, payload.RegistrationID, ports.EmailTemplateData{OTP: payload.OTP, ExpiresAt: payload.ExpiresAt, ExpiresInSeconds: expiresInSeconds(payload.ExpiresAt)}, err
	case eventPasswordResetOTP:
		var payload otpPayload
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return nil, "", uuid.Nil, ports.EmailTemplateData{}, err
		}
		notification, err := entities.NewNotification(env.MessageID, constants.TemplateForgotPasswordOTP, locale, nil, &payload.AccountID, nil)
		return notification, constants.TemplateForgotPasswordOTP, payload.AccountID, ports.EmailTemplateData{OTP: payload.OTP, ExpiresAt: payload.ExpiresAt, ExpiresInSeconds: expiresInSeconds(payload.ExpiresAt)}, err
	case eventGoogleUnlinkOTP:
		var payload otpPayload
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return nil, "", uuid.Nil, ports.EmailTemplateData{}, err
		}
		notification, err := entities.NewNotification(env.MessageID, constants.TemplateGoogleUnlinkOTP, locale, nil, &payload.AccountID, nil)
		return notification, constants.TemplateGoogleUnlinkOTP, payload.AccountID, ports.EmailTemplateData{OTP: payload.OTP, ExpiresAt: payload.ExpiresAt, ExpiresInSeconds: expiresInSeconds(payload.ExpiresAt)}, err
	case eventAccountInvite:
		var payload invitePayload
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return nil, "", uuid.Nil, ports.EmailTemplateData{}, err
		}
		notification, err := entities.NewNotification(env.MessageID, constants.TemplateAccountInvite, locale, nil, nil, &payload.InviteID)
		inviterName := "LittleCafe"
		if payload.InvitedBy != uuid.Nil {
			if name, lookupErr := w.contacts.GetAccountDisplayName(ctx, payload.InvitedBy); lookupErr == nil && strings.TrimSpace(name) != "" {
				inviterName = name
			} else if w.log != nil {
				w.log.Warn("notification: inviter lookup failed", zap.Error(lookupErr), zap.String("inviteId", payload.InviteID.String()))
			}
		}
		branchName := "LittleCafe"
		if payload.BranchID != uuid.Nil {
			if name, lookupErr := w.contacts.GetBranchName(ctx, payload.BranchID); lookupErr == nil && strings.TrimSpace(name) != "" {
				branchName = name
			} else if w.log != nil {
				w.log.Warn("notification: branch lookup failed", zap.Error(lookupErr), zap.String("inviteId", payload.InviteID.String()))
			}
		}
		role := strings.TrimSpace(payload.Role)
		if role == "" {
			role = "STAFF"
		}
		return notification, constants.TemplateAccountInvite, payload.InviteID, ports.EmailTemplateData{
			ExpiresAt:        payload.ExpiresAt,
			ExpiresInSeconds: expiresInSeconds(payload.ExpiresAt),
			InviteURL:        w.inviteURL(payload.Token),
			InviterName:      inviterName,
			Role:             role,
			BranchName:       branchName,
		}, err
	default:
		return nil, "", uuid.Nil, ports.EmailTemplateData{}, fmt.Errorf("notification: unknown event %q", env.EventType)
	}
}

func expiresInSeconds(at time.Time) int {
	return int(time.Until(at).Seconds())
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
	case constants.TemplateAccountInvite:
		email, err = w.contacts.GetAccountInviteContact(ctx, id)
	case constants.TemplateRegistrationOTP:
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
