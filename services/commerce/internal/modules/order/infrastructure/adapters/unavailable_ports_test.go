package adapters

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
)

func TestUnavailablePortsFailClosed(t *testing.T) {
	t.Parallel()

	adapter := NewUnavailablePorts()
	ctx := context.Background()
	checks := []error{}
	_, err := adapter.GetItems(ctx, uuid.New(), nil)
	checks = append(checks, err)
	checks = append(checks, adapter.ValidatePickupSlot(ctx, uuid.New(), time.Time{}, time.Time{}))
	_, err = adapter.VerifyPayment(ctx, uuid.New(), "ref")
	checks = append(checks, err)
	_, err = adapter.RequestRefund(ctx, ports.RefundRequest{})
	checks = append(checks, err)
	_, err = adapter.IsAssigned(ctx, uuid.New(), uuid.New())
	checks = append(checks, err)

	for _, check := range checks {
		var appErr *apperror.Error
		if check == nil {
			t.Fatal("expected an error, got nil")
		}
		if !errors.As(check, &appErr) || appErr.Status != http.StatusServiceUnavailable {
			t.Fatalf("error = %v, want 503 apperror", check)
		}
	}
}
