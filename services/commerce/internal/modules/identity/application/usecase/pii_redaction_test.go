package usecase

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// TestAuditDetailsContainNoPII guards the FR-052/SC-010 rule: audit entries keep
// IDs, roles and flags, never email, phone, password, OTP or reset/invite
// tokens.
func TestAuditDetailsContainNoPII(t *testing.T) {
	recorder := newFakeAuditRecorder(&fakeUnitOfWork{})
	helper := newAuditHelper(recorder)
	accountID := uuid.New()
	branchID := uuid.New()
	ctx := context.Background()

	_ = helper.roleGranted(ctx, accountID, uuid.New(), uuid.New(), roleslug.Staff, &branchID)
	_ = helper.roleRevoked(ctx, accountID, uuid.New(), uuid.New(), roleslug.Staff, &branchID, nil)
	_ = helper.accountInviteCreated(ctx, accountID, uuid.New(), roleslug.Staff, branchID)
	_ = helper.childCreated(ctx, accountID, uuid.New(), uuid.New())
	_ = helper.guardianLinkCreated(ctx, accountID, uuid.New(), uuid.New())
	_ = helper.refreshReuse(ctx, accountID, uuid.New())
	_ = helper.logoutAll(ctx, accountID, 3)

	forbidden := []string{"guardian@example.com", "+84901234567", "password", "123456", "reset-token", "invite-token"}
	for _, entry := range recorder.entries {
		raw, err := json.Marshal(entry.Detail)
		if err != nil {
			t.Fatalf("marshal detail: %v", err)
		}
		text := strings.ToLower(string(raw))
		for _, value := range forbidden {
			if strings.Contains(text, value) {
				t.Fatalf("audit detail leaked %q: %s", value, text)
			}
		}
	}
}
