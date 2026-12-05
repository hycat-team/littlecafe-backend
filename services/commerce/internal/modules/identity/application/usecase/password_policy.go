package usecase

import (
	"strconv"
	"unicode"
	"unicode/utf8"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

const (
	passwordMinLength = 8
	passwordMaxLength = 128
)

// validateNewPassword mirrors the shared password_complexity validator for the
// reset/change endpoints, whose OpenAPI schemas document length only.
func validateNewPassword(password string) *apperror.Error {
	length := utf8.RuneCountInString(password)
	if length < passwordMinLength {
		return apperror.NewBadRequest(i18n.ValidationMin, i18n.FieldLabelKey("newPassword"), strconv.Itoa(passwordMinLength))
	}
	if length > passwordMaxLength {
		return apperror.NewBadRequest(i18n.ValidationMaxStr, i18n.FieldLabelKey("newPassword"), strconv.Itoa(passwordMaxLength))
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit || !hasSpecial {
		return apperror.NewBadRequest(i18n.ValidationPasswordComplexity, i18n.FieldLabelKey("newPassword"))
	}
	return nil
}
