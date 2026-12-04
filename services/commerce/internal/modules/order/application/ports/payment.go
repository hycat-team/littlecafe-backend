package ports

import (
	"context"
	"time"

	"github.com/google/uuid"

	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
)

// PaymentResult is a verified payment result from the payment feature.
type PaymentResult struct {
	Reference string
	Method    orderconstants.PaymentMethod
	PaidAt    time.Time
}

// PaymentPort verifies payment information with the payment feature/contract.
type PaymentPort interface {
	VerifyPayment(ctx context.Context, orderID uuid.UUID, reference string) (PaymentResult, error)
}
