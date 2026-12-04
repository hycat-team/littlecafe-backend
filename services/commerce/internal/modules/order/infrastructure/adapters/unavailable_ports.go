package adapters

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

// UnavailablePorts is the fail-closed adapter used until the owning feature
// (menu, payment/refund, assignment) provides its real implementation.
// It never fabricates data; callers receive ServiceUnavailable.
type UnavailablePorts struct{}

func NewUnavailablePorts() *UnavailablePorts { return &UnavailablePorts{} }

var _ ports.MenuReader = (*UnavailablePorts)(nil)
var _ ports.PaymentPort = (*UnavailablePorts)(nil)
var _ ports.RefundPort = (*UnavailablePorts)(nil)
var _ ports.AssignmentChecker = (*UnavailablePorts)(nil)

func unavailable() error {
	return apperror.NewServiceUnavailable(i18n.ErrorUpstreamUnavailable)
}

func (p *UnavailablePorts) GetItems(context.Context, uuid.UUID, []uuid.UUID) ([]ports.MenuItem, error) {
	return nil, unavailable()
}

func (p *UnavailablePorts) ValidatePickupSlot(context.Context, uuid.UUID, time.Time, time.Time) error {
	return unavailable()
}

func (p *UnavailablePorts) VerifyPayment(context.Context, uuid.UUID, string) (ports.PaymentResult, error) {
	return ports.PaymentResult{}, unavailable()
}

func (p *UnavailablePorts) RequestRefund(context.Context, ports.RefundRequest) (string, error) {
	return "", unavailable()
}

func (p *UnavailablePorts) IsAssigned(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, unavailable()
}
