package errors

import (
	"errors"
	"net/http"
	"testing"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
)

func TestBusinessErrorCodes(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"invalid state", ErrInvalidState(), http.StatusConflict, CodeOrderInvalidState},
		{"not cancellable", ErrNotCancellable(), http.StatusConflict, CodeOrderNotCancellable},
		{"menu item", ErrMenuItemUnavailable(), http.StatusConflict, CodeMenuItemUnavailable},
		{"pickup slot", ErrPickupSlotUnavailable(), http.StatusConflict, CodePickupSlotUnavailable},
		{"forbidden", ErrForbidden(), http.StatusForbidden, ""},
		{"not found", ErrNotFound(), http.StatusNotFound, ""},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var appErr *apperror.Error
			if !errors.As(tc.err, &appErr) {
				t.Fatalf("error = %T, want *apperror.Error", tc.err)
			}
			if appErr.Status != tc.status || appErr.Code != tc.code {
				t.Fatalf("status/code = %d/%q, want %d/%q", appErr.Status, appErr.Code, tc.status, tc.code)
			}
		})
	}
}
