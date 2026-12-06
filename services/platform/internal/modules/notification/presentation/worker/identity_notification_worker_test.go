package worker

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	platformconfig "github.com/hycat-team/littlecafe-backend/services/platform/internal/config"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/ports"
	emailuc "github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/usecase/email"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/infrastructure/emailtemplate"
	"github.com/hycat-team/littlecafe-backend/shared/application/event"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
)

type fakeNotifications struct {
	byID      map[uuid.UUID]*entities.Notification
	byMessage map[uuid.UUID]*entities.Notification
}

func newFakeNotifications() *fakeNotifications {
	return &fakeNotifications{byID: make(map[uuid.UUID]*entities.Notification), byMessage: make(map[uuid.UUID]*entities.Notification)}
}

func (f *fakeNotifications) GetByID(_ context.Context, id uuid.UUID) (*entities.Notification, error) {
	return f.byID[id], nil
}
func (f *fakeNotifications) GetByMessageID(_ context.Context, messageID uuid.UUID) (*entities.Notification, error) {
	return f.byMessage[messageID], nil
}
func (f *fakeNotifications) Create(_ context.Context, notification *entities.Notification) error {
	f.byID[notification.ID] = notification
	f.byMessage[notification.MessageID] = notification
	return nil
}
func (f *fakeNotifications) UpdateStatus(_ context.Context, id uuid.UUID, status constants.Status, attempts int, sentAt *time.Time, lastError *string) error {
	notification := f.byID[id]
	if notification != nil {
		notification.Status = status
		notification.Attempts = attempts
		notification.SentAt = sentAt
		notification.LastError = lastError
	}
	return nil
}
func (f *fakeNotifications) List(context.Context, repositories.NotificationFilter, int) ([]*entities.Notification, error) {
	return nil, nil
}

type fakeAttempts struct{ created int }

func (f *fakeAttempts) Create(context.Context, *entities.DeliveryAttempt) error {
	f.created++
	return nil
}
func (f *fakeAttempts) ListByNotificationID(context.Context, uuid.UUID) ([]*entities.DeliveryAttempt, error) {
	return nil, nil
}

type fakeContacts struct {
	email string
	err   error
}

func (f fakeContacts) GetAccountContact(context.Context, uuid.UUID) (string, error) {
	return f.email, f.err
}
func (f fakeContacts) GetAccountInviteContact(context.Context, uuid.UUID) (string, error) {
	return f.email, f.err
}
func (f fakeContacts) GetRegistrationContact(context.Context, uuid.UUID) (string, error) {
	return f.email, f.err
}
func (f fakeContacts) GetAccountDisplayName(context.Context, uuid.UUID) (string, error) {
	return "E2E Admin", f.err
}
func (f fakeContacts) GetBranchName(context.Context, uuid.UUID) (string, error) {
	return "E2E Branch A", f.err
}

type fakeSender struct {
	sent []ports.EmailMessage
	err  error
}

func (f *fakeSender) Send(_ context.Context, message ports.EmailMessage) error {
	f.sent = append(f.sent, message)
	return f.err
}

type fakeConsumer struct{}

func (fakeConsumer) RegisterTypedHandler(string, func(context.Context, event.Message) error, event.ConsumerOpts) error {
	return nil
}

type fakeUnitOfWork struct{}

func (fakeUnitOfWork) Execute(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fakeInbox struct {
	messages map[uuid.UUID]*sharedrepos.InboxMessage
}

func newFakeInbox() *fakeInbox {
	return &fakeInbox{messages: make(map[uuid.UUID]*sharedrepos.InboxMessage)}
}

func (f *fakeInbox) Claim(_ context.Context, consumer string, messageID uuid.UUID) (bool, error) {
	if _, ok := f.messages[messageID]; ok {
		return false, nil
	}
	f.messages[messageID] = &sharedrepos.InboxMessage{Consumer: consumer, MessageID: messageID}
	return true, nil
}

func (f *fakeInbox) Get(_ context.Context, _ string, messageID uuid.UUID) (*sharedrepos.InboxMessage, error) {
	message, ok := f.messages[messageID]
	if !ok {
		return nil, errors.New("inbox not found")
	}
	return message, nil
}

func (f *fakeInbox) MarkProcessed(_ context.Context, _ string, messageID uuid.UUID, at time.Time) error {
	if message, ok := f.messages[messageID]; ok {
		message.ProcessedAt = &at
	}
	return nil
}

func testWorker(t *testing.T, enabled bool, contacts fakeContacts, sender *fakeSender) (*IdentityNotificationWorker, *fakeNotifications, *fakeAttempts) {
	t.Helper()
	cfg := &platformconfig.Config{}
	cfg.Email.Enabled = enabled
	cfg.Notification.WebBaseURL = "https://web.test"
	cfg.Notification.AcceptInvitePath = "/accept"
	cfg.Notification.EmailSendTimeoutSeconds = 5
	notifications := newFakeNotifications()
	attempts := &fakeAttempts{}
	send, err := emailuc.NewSendNotificationUseCase(emailuc.SendNotificationUseCaseDeps{
		Notifications: notifications,
		Attempts:      attempts,
		Sender:        sender,
		Renderer:      emailtemplate.New(),
		Enabled:       enabled,
		Timeout:       5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewSendNotificationUseCase: %v", err)
	}
	w, err := NewIdentityNotificationWorker(cfg, nil, fakeConsumer{}, notifications, contacts, send, fakeUnitOfWork{}, newFakeInbox())
	if err != nil {
		t.Fatalf("NewIdentityNotificationWorker: %v", err)
	}
	return w, notifications, attempts
}

func otpEnvelope(t *testing.T, eventType string, accountID *uuid.UUID, registrationID *uuid.UUID, otp string) []byte {
	t.Helper()
	payload := map[string]any{"otp": otp, "expiresAt": time.Now().Add(15 * time.Minute)}
	if accountID != nil {
		payload["accountId"] = accountID.String()
	}
	if registrationID != nil {
		payload["registrationId"] = registrationID.String()
	}
	raw, _ := json.Marshal(payload)
	envelope, err := json.Marshal(map[string]any{
		"messageId":  uuid.New().String(),
		"eventType":  eventType,
		"locale":     "vi",
		"occurredAt": time.Now().UTC(),
		"payload":    json.RawMessage(raw),
	})
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}
	return envelope
}

func TestWorkerSendsRegistrationOTP(t *testing.T) {
	sender := &fakeSender{}
	w, notifications, attempts := testWorker(t, true, fakeContacts{email: "guardian@example.com"}, sender)
	registrationID := uuid.New()
	body := otpEnvelope(t, eventRegistrationOTP, nil, &registrationID, "123456")
	if err := w.handle(context.Background(), event.Message{Body: body}); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(sender.sent) != 1 || !strings.Contains(sender.sent[0].HTMLBody, "123456") {
		t.Fatalf("sent = %+v", sender.sent)
	}
	if len(notifications.byMessage) != 1 {
		t.Fatalf("notifications = %d", len(notifications.byMessage))
	}
	for _, n := range notifications.byMessage {
		if n.Status != constants.StatusSent || n.Attempts != 1 {
			t.Fatalf("notification = %+v", n)
		}
	}
	if attempts.created != 1 {
		t.Fatalf("attempts = %d", attempts.created)
	}
}

func TestWorkerName(t *testing.T) {
	w, _, _ := testWorker(t, true, fakeContacts{email: "guardian@example.com"}, &fakeSender{})
	if w.Name() != "identity-notification" {
		t.Fatalf("Name = %q", w.Name())
	}
}

func TestWorkerDuplicateEventDoesNotSendAgain(t *testing.T) {
	sender := &fakeSender{}
	w, _, _ := testWorker(t, true, fakeContacts{email: "guardian@example.com"}, sender)
	registrationID := uuid.New()
	body := otpEnvelope(t, eventRegistrationOTP, nil, &registrationID, "123456")
	if err := w.handle(context.Background(), event.Message{Body: body}); err != nil {
		t.Fatalf("first handle: %v", err)
	}
	if err := w.handle(context.Background(), event.Message{Body: body}); err != nil {
		t.Fatalf("duplicate handle: %v", err)
	}
	if len(sender.sent) != 1 {
		t.Fatalf("duplicate event sent %d emails, want 1", len(sender.sent))
	}
}

func TestWorkerClaimedByCrashedDeliveryRetriesSend(t *testing.T) {
	sender := &fakeSender{}
	w, _, _ := testWorker(t, true, fakeContacts{email: "guardian@example.com"}, sender)
	registrationID := uuid.New()
	body := otpEnvelope(t, eventRegistrationOTP, nil, &registrationID, "654321")

	var envelope struct {
		MessageID uuid.UUID `json:"messageId"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("unmarshal envelope: %v", err)
	}
	notifications := w.notifications.(*fakeNotifications)
	inbox := w.inbox.(*fakeInbox)
	inbox.messages[envelope.MessageID] = &sharedrepos.InboxMessage{
		Consumer:  w.cfg.Notification.IdentityQueue,
		MessageID: envelope.MessageID,
	}
	late, err := entities.NewNotification(envelope.MessageID, constants.TemplateRegistrationOTP, constants.LocaleVI, &registrationID, nil, nil)
	if err != nil {
		t.Fatalf("NewNotification: %v", err)
	}
	// Simulate the first lookup racing before the owning transaction commits.
	w.notifications = &lateNotificationStore{
		notification: late,
		fallback:     notifications,
	}

	if err := w.handle(context.Background(), event.Message{Body: body}); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(sender.sent) != 1 {
		t.Fatalf("sent = %d, want 1", len(sender.sent))
	}
}

type lateNotificationStore struct {
	lookups      int
	notification *entities.Notification
	fallback     *fakeNotifications
}

func (f *lateNotificationStore) GetByID(ctx context.Context, id uuid.UUID) (*entities.Notification, error) {
	return f.fallback.GetByID(ctx, id)
}
func (f *lateNotificationStore) GetByMessageID(context.Context, uuid.UUID) (*entities.Notification, error) {
	f.lookups++
	if f.lookups == 1 {
		return nil, nil
	}
	return f.notification, nil
}
func (f *lateNotificationStore) Create(ctx context.Context, notification *entities.Notification) error {
	return f.fallback.Create(ctx, notification)
}
func (f *lateNotificationStore) UpdateStatus(ctx context.Context, id uuid.UUID, status constants.Status, attempts int, sentAt *time.Time, lastError *string) error {
	return f.fallback.UpdateStatus(ctx, id, status, attempts, sentAt, lastError)
}
func (f *lateNotificationStore) List(ctx context.Context, filter repositories.NotificationFilter, limit int) ([]*entities.Notification, error) {
	return f.fallback.List(ctx, filter, limit)
}

func TestWorkerSendsInviteURL(t *testing.T) {
	sender := &fakeSender{}
	w, _, _ := testWorker(t, true, fakeContacts{email: "invitee@example.com"}, sender)
	inviteID := uuid.New()
	payload, _ := json.Marshal(map[string]any{
		"inviteId":  inviteID.String(),
		"token":     "invite-token",
		"expiresAt": time.Now().Add(72 * time.Hour),
		"role":      "MANAGER",
		"branchId":  uuid.New().String(),
		"invitedBy": uuid.New().String(),
	})
	body, _ := json.Marshal(map[string]any{
		"messageId": uuid.New().String(),
		"eventType": eventAccountInvite,
		"locale":    "en",
		"payload":   json.RawMessage(payload),
	})
	if err := w.handle(context.Background(), event.Message{Body: body}); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(sender.sent) != 1 || !strings.Contains(sender.sent[0].HTMLBody, "https://web.test/accept?token=invite-token") {
		t.Fatalf("sent = %+v", sender.sent)
	}
	if !strings.Contains(sender.sent[0].HTMLBody, "E2E Admin") || !strings.Contains(sender.sent[0].HTMLBody, "MANAGER") || !strings.Contains(sender.sent[0].HTMLBody, "E2E Branch A") {
		t.Fatalf("invite email missing role/branch/inviter: %+v", sender.sent[0])
	}
}

func TestWorkerDedupesMessage(t *testing.T) {
	sender := &fakeSender{}
	w, _, _ := testWorker(t, true, fakeContacts{email: "guardian@example.com"}, sender)
	accountID := uuid.New()
	body := otpEnvelope(t, eventPasswordResetOTP, &accountID, nil, "123456")
	if err := w.handle(context.Background(), event.Message{Body: body}); err != nil {
		t.Fatalf("first handle: %v", err)
	}
	if err := w.handle(context.Background(), event.Message{Body: body}); err != nil {
		t.Fatalf("second handle: %v", err)
	}
	if len(sender.sent) != 1 {
		t.Fatalf("sent = %d, want 1", len(sender.sent))
	}
}

func TestWorkerDisabledEmailMarksSkipped(t *testing.T) {
	sender := &fakeSender{}
	w, notifications, _ := testWorker(t, false, fakeContacts{email: "guardian@example.com"}, sender)
	accountID := uuid.New()
	if err := w.handle(context.Background(), event.Message{Body: otpEnvelope(t, eventGoogleUnlinkOTP, &accountID, nil, "123456")}); err != nil {
		t.Fatalf("handle: %v", err)
	}
	if len(sender.sent) != 0 {
		t.Fatal("disabled email must not call the sender")
	}
	for _, n := range notifications.byMessage {
		if n.Status != constants.StatusSkipped {
			t.Fatalf("status = %s, want SKIPPED", n.Status)
		}
	}
}

func TestWorkerContactFailureIsRetryable(t *testing.T) {
	sender := &fakeSender{}
	w, _, _ := testWorker(t, true, fakeContacts{err: errors.New("grpc down")}, sender)
	accountID := uuid.New()
	err := w.handle(context.Background(), event.Message{Body: otpEnvelope(t, eventPasswordResetOTP, &accountID, nil, "123456")})
	var retry event.RetryableError
	if !errors.As(err, &retry) {
		t.Fatalf("error = %v, want RetryableError", err)
	}
}

func TestWorkerUnknownEventIsPermanent(t *testing.T) {
	sender := &fakeSender{}
	w, _, _ := testWorker(t, true, fakeContacts{email: "guardian@example.com"}, sender)
	body, _ := json.Marshal(map[string]any{"messageId": uuid.New().String(), "eventType": "identity.unknown", "payload": map[string]any{}})
	err := w.handle(context.Background(), event.Message{Body: body})
	var permanent event.PermanentError
	if !errors.As(err, &permanent) {
		t.Fatalf("error = %v, want PermanentError", err)
	}
}
