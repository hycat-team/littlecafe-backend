package errors

import (
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

// Business error codes registered in OpenAPI x-error-codes.
const (
	CodeOrderInvalidState     = "ORDER_0001"
	CodeOrderNotCancellable   = "ORDER_0002"
	CodeMenuItemUnavailable   = "ORDER_0003"
	CodePickupSlotUnavailable = "ORDER_0004"
)

// ErrNotFound is returned when an order does not exist or is not visible to
// the caller. The handler maps it to 404 without leaking existence.
func ErrNotFound() error { return apperror.NewNotFound("") }

// ErrInvalidState is returned when a state transition is not allowed.
func ErrInvalidState() error {
	return withCode(apperror.NewConflict(""), CodeOrderInvalidState)
}

// ErrNotCancellable is returned when the order is not eligible for cancellation.
func ErrNotCancellable() error {
	return withCode(apperror.NewConflict(""), CodeOrderNotCancellable)
}

// ErrMenuItemUnavailable is returned when a requested menu item is missing or
// no longer served.
func ErrMenuItemUnavailable() error {
	return withCode(apperror.NewConflict(""), CodeMenuItemUnavailable)
}

// ErrPickupSlotUnavailable is returned when the menu contract rejects a pickup slot.
func ErrPickupSlotUnavailable() error {
	return withCode(apperror.NewConflict(""), CodePickupSlotUnavailable)
}

// ErrForbidden is returned when the caller lacks ownership/branch/assignment.
func ErrForbidden() error { return apperror.NewForbidden(i18n.ErrorForbiddenAccess) }

// ErrInvalidInput wraps a validation message key.
func ErrInvalidInput(messageKey string, args ...any) error {
	return apperror.NewBadRequest(messageKey, args...)
}

// ErrServiceUnavailable is returned when a required external feature is not
// available yet (fail closed, never fabricate data).
func ErrServiceUnavailable() error {
	return apperror.NewServiceUnavailable(i18n.ErrorUpstreamUnavailable)
}

func withCode(err *apperror.Error, code string) error {
	err.Code = code
	return err
}
