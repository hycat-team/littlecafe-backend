package constants

// PaymentMethod is the payment channel chosen for an order.
type PaymentMethod string

const (
	PaymentMethodWallet   PaymentMethod = "WALLET"
	PaymentMethodDirectQR PaymentMethod = "DIRECT_QR"
	PaymentMethodCash     PaymentMethod = "CASH"
)

// IsValid reports whether the payment method is approved.
func (m PaymentMethod) IsValid() bool {
	switch m {
	case PaymentMethodWallet, PaymentMethodDirectQR, PaymentMethodCash:
		return true
	default:
		return false
	}
}
