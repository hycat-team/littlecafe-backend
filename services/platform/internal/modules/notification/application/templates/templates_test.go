package templates

import (
	"strings"
	"testing"
	"time"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
)

func TestRenderAllTemplatesInBothLocales(t *testing.T) {
	expires := time.Date(2026, time.December, 5, 10, 0, 0, 0, time.UTC)
	for _, name := range []string{RegistrationOtp, ForgotPasswordOtp, GoogleUnlinkOtp, AccountInvite} {
		for _, locale := range []constants.Locale{constants.LocaleVI, constants.LocaleEN} {
			subject, body, err := Render(name, locale, Data{
				OTP:       "123456",
				ExpiresAt: expires,
				InviteURL: "https://web.test/accept?token=abc",
			})
			if err != nil {
				t.Fatalf("Render(%s,%s): %v", name, locale, err)
			}
			if strings.TrimSpace(subject) == "" || !strings.Contains(body, "2026-12-05") {
				t.Fatalf("render(%s,%s) subject/body = %q/%q", name, locale, subject, body)
			}
			if name == AccountInvite {
				if !strings.Contains(body, "https://web.test/accept?token=abc") {
					t.Fatalf("invite body missing URL: %q", body)
				}
			} else if !strings.Contains(body, "123456") {
				t.Fatalf("OTP body missing code: %q", body)
			}
		}
	}
}

func TestRenderRejectsUnknownTemplate(t *testing.T) {
	if _, _, err := Render("Unknown", constants.LocaleVI, Data{}); err == nil {
		t.Fatal("unknown template must fail")
	}
}
