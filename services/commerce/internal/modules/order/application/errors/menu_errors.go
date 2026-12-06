package errors

import (
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

// Business error codes for Menu catalog (OpenAPI x-error-codes).
const (
	CodeMenuItemInvalidState   = "ORDER_0005"
	CodeOverrideConflict       = "ORDER_0006"
	CodePickupSlotFull         = "ORDER_0007"
	CodeCapacityBelowReserved  = "ORDER_0008"
	CodePickupSlotInvalidState = "ORDER_0009"
)

func ErrNotFound() error { return apperror.NewNotFound("") }

func ErrForbidden() error { return apperror.NewForbidden(i18n.ErrorForbiddenAccess) }

func ErrInvalidInput(messageKey string, args ...any) error {
	return apperror.NewBadRequest(messageKey, args...)
}

func ErrMenuItemInvalidState() error {
	return withCode(apperror.NewConflict(""), CodeMenuItemInvalidState)
}

func ErrOverrideConflict() error {
	return withCode(apperror.NewConflict(""), CodeOverrideConflict)
}

func ErrPickupSlotFull() error {
	return withCode(apperror.NewConflict(""), CodePickupSlotFull)
}

func ErrCapacityBelowReserved() error {
	return withCode(apperror.NewConflict(""), CodeCapacityBelowReserved)
}

func ErrPickupSlotInvalidState() error {
	return withCode(apperror.NewConflict(""), CodePickupSlotInvalidState)
}

func ErrServiceUnavailable() error {
	return apperror.NewServiceUnavailable(i18n.ErrorUpstreamUnavailable)
}

func withCode(err *apperror.Error, code string) error {
	err.Code = code
	return err
}
