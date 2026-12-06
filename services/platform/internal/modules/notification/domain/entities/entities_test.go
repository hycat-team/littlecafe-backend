package entities

import (
	"testing"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
)

func TestNotificationEntity(t *testing.T) {
	registrationID := uuid.New()
	notification, err := NewNotification(uuid.New(), "RegistrationOtp", constants.LocaleVI, &registrationID, nil, nil)
	if err != nil {
		t.Fatalf("NewNotification: %v", err)
	}
	if notification.Channel != constants.ChannelEmail || notification.Status != constants.StatusPending || !notification.IsPending() {
		t.Fatalf("notification = %+v", notification)
	}
	if notification.TableName() != "notification.notifications" {
		t.Fatalf("TableName = %q", notification.TableName())
	}
	notification.Status = constants.StatusSent
	if notification.IsPending() {
		t.Fatal("a sent notification is not pending")
	}
}

func TestDeliveryAttemptEntity(t *testing.T) {
	attempt, err := NewDeliveryAttempt(uuid.New(), 1, "brevo", constants.StatusSent, nil, nil)
	if err != nil {
		t.Fatalf("NewDeliveryAttempt: %v", err)
	}
	if attempt.AttemptNo != 1 || attempt.Provider != "brevo" || attempt.Status != constants.StatusSent {
		t.Fatalf("attempt = %+v", attempt)
	}
	if attempt.TableName() != "notification.delivery_attempts" {
		t.Fatalf("TableName = %q", attempt.TableName())
	}
}
