package email

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/templates"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/infrastructure/brevo"
	"github.com/hycat-team/littlecafe-backend/shared/application/event"
)

type fakeNotifications struct {
	notification *entities.Notification
	updateErr    error
	status       constants.Status
}

func (f *fakeNotifications) GetByID(context.Context, uuid.UUID) (*entities.Notification, error) {
	return f.notification, nil
}
func (f *fakeNotifications) GetByMessageID(context.Context, uuid.UUID) (*entities.Notification, error) {
	return nil, nil
}
func (f *fakeNotifications) Create(context.Context, *entities.Notification) error { return nil }
func (f *fakeNotifications) UpdateStatus(_ context.Context, _ uuid.UUID, status constants.Status, _ int, _ *time.Time, _ *string) error {
	f.status = status
	return f.updateErr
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

type fakeSender struct {
	err  error
	sent int
}

func (f *fakeSender) Send(context.Context, ports.EmailMessage) error {
	f.sent++
	return f.err
}

func newNotification(t *testing.T) *entities.Notification {
	t.Helper()
	registrationID := uuid.New()
	notification, err := entities.NewNotification(uuid.New(), templates.RegistrationOtp, constants.LocaleVI, &registrationID, nil, nil)
	if err != nil {
		t.Fatalf("NewNotification: %v", err)
	}
	return notification
}

func TestSendNotificationSuccess(t *testing.T) {
	notifications := &fakeNotifications{}
	attempts := &fakeAttempts{}
	sender := &fakeSender{}
	uc, err := NewSendNotificationUseCase(SendNotificationUseCaseDeps{
		Notifications: notifications,
		Attempts:      attempts,
		Sender:        sender,
		Enabled:       true,
		Timeout:       time.Second,
	})
	if err != nil {
		t.Fatalf("NewSendNotificationUseCase: %v", err)
	}
	notification := newNotification(t)
	if err := uc.Send(context.Background(), notification, "guardian@example.com", templates.RegistrationOtp, templates.Data{OTP: "123456", ExpiresAt: time.Now(), ExpiresInSeconds: 900}); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if sender.sent != 1 || attempts.created != 1 || notifications.status != constants.StatusSent {
		t.Fatalf("sent/attempts/status = %d/%d/%s", sender.sent, attempts.created, notifications.status)
	}
}

func TestSendNotificationDisabledMarksSkipped(t *testing.T) {
	notifications := &fakeNotifications{}
	sender := &fakeSender{}
	uc, _ := NewSendNotificationUseCase(SendNotificationUseCaseDeps{
		Notifications: notifications,
		Attempts:      &fakeAttempts{},
		Sender:        sender,
		Enabled:       false,
	})
	if err := uc.Send(context.Background(), newNotification(t), "guardian@example.com", templates.RegistrationOtp, templates.Data{}); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if sender.sent != 0 || notifications.status != constants.StatusSkipped {
		t.Fatalf("sent/status = %d/%s", sender.sent, notifications.status)
	}
}

func TestSendNotificationClassifiesProviderErrors(t *testing.T) {
	cases := map[string]struct {
		err       error
		retryable bool
	}{
		"permanent": {err: brevo.SendError{Err: errors.New("400"), Permanent: true}},
		"retryable": {err: brevo.SendError{Err: errors.New("503")}, retryable: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			notifications := &fakeNotifications{}
			uc, _ := NewSendNotificationUseCase(SendNotificationUseCaseDeps{
				Notifications: notifications,
				Attempts:      &fakeAttempts{},
				Sender:        &fakeSender{err: tc.err},
				Enabled:       true,
				Timeout:       time.Second,
			})
			err := uc.Send(context.Background(), newNotification(t), "guardian@example.com", templates.RegistrationOtp, templates.Data{OTP: "123456", ExpiresInSeconds: 900})
			if tc.retryable {
				var retry event.RetryableError
				if !errors.As(err, &retry) {
					t.Fatalf("error = %v, want RetryableError", err)
				}
			} else {
				var permanent event.PermanentError
				if !errors.As(err, &permanent) {
					t.Fatalf("error = %v, want PermanentError", err)
				}
			}
			if notifications.status != constants.StatusFailed {
				t.Fatalf("status = %s", notifications.status)
			}
		})
	}
}

func TestSendNotificationUnknownTemplateIsPermanent(t *testing.T) {
	uc, _ := NewSendNotificationUseCase(SendNotificationUseCaseDeps{
		Notifications: &fakeNotifications{},
		Attempts:      &fakeAttempts{},
		Sender:        &fakeSender{},
		Enabled:       true,
	})
	err := uc.Send(context.Background(), newNotification(t), "guardian@example.com", "Unknown", templates.Data{})
	var permanent event.PermanentError
	if !errors.As(err, &permanent) {
		t.Fatalf("error = %v, want PermanentError", err)
	}
}

func TestSendNotificationUpdateFailureIsRetryable(t *testing.T) {
	uc, _ := NewSendNotificationUseCase(SendNotificationUseCaseDeps{
		Notifications: &fakeNotifications{updateErr: errors.New("db down")},
		Attempts:      &fakeAttempts{},
		Sender:        &fakeSender{},
		Enabled:       true,
	})
	err := uc.Send(context.Background(), newNotification(t), "guardian@example.com", templates.RegistrationOtp, templates.Data{OTP: "123456", ExpiresInSeconds: 900})
	var retry event.RetryableError
	if !errors.As(err, &retry) {
		t.Fatalf("error = %v, want RetryableError", err)
	}
}
