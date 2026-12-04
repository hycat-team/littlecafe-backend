package ports

import (
	"context"

	"github.com/google/uuid"
)

// RefundRequest asks the payment/refund feature to credit a cancellation.
type RefundRequest struct {
	OrderID   uuid.UUID
	AccountID *uuid.UUID
	Amount    int64
	Reason    string
}

// RefundPort requests a refund through the payment/refund feature/contract.
// The order only leaves CANCELLED for REFUNDED after the port confirms credit.
type RefundPort interface {
	RequestRefund(ctx context.Context, request RefundRequest) (reference string, err error)
}
