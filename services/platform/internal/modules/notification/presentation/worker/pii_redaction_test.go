package worker

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/application/event"
)

// TestNotificationRowsContainNoPII verifies the persisted notification row does
// not contain the recipient address, OTP or invite token.
func TestNotificationRowsContainNoPII(t *testing.T) {
	sender := &fakeSender{}
	w, notifications, _ := testWorker(t, true, fakeContacts{email: "guardian@example.com"}, sender)
	body := otpEnvelope(t, eventRegistrationOTP, nil, ptrUUID(uuid.New()), "123456")
	if err := w.handle(context.Background(), event.Message{Body: body}); err != nil {
		t.Fatalf("handle: %v", err)
	}
	for _, notification := range notifications.byMessage {
		raw, err := json.Marshal(notification)
		if err != nil {
			t.Fatalf("marshal notification: %v", err)
		}
		text := strings.ToLower(string(raw))
		for _, value := range []string{"guardian@example.com", "123456", "reset-token", "invite-token"} {
			if strings.Contains(text, value) {
				t.Fatalf("notification leaked %q: %s", value, text)
			}
		}
	}
}

func ptrUUID(value uuid.UUID) *uuid.UUID { return &value }
