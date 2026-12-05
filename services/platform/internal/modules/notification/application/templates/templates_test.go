package templates

import (
	"strings"
	"testing"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
)

func TestRenderAllTemplatesInBothLocales(t *testing.T) {
	for _, name := range []string{RegistrationOtp, ForgotPasswordOtp, GoogleUnlinkOtp, AccountInvite} {
		for _, locale := range []constants.Locale{constants.LocaleVI, constants.LocaleEN} {
			seconds := 900
			if name == AccountInvite {
				seconds = 72 * 3600
			}
			rendered, err := Render(name, locale, Data{
				OTP:              "123456",
				ExpiresInSeconds: seconds,
				InviteURL:        "https://web.test/accept?token=abc",
				InviterName:      "E2E Admin",
				Role:             "MANAGER",
				BranchName:       "E2E Branch A",
			})
			if err != nil {
				t.Fatalf("Render(%s,%s): %v", name, locale, err)
			}
			if strings.TrimSpace(rendered.Subject) == "" || strings.TrimSpace(rendered.HTML) == "" || strings.TrimSpace(rendered.Text) == "" {
				t.Fatalf("Render(%s,%s) returned empty subject/html/text", name, locale)
			}
			if strings.Contains(rendered.HTML, "style=") {
				t.Fatalf("%s/%s HTML must not contain inline CSS", name, locale)
			}
			if strings.Contains(rendered.HTML, "support") || strings.Contains(rendered.Text, "support") {
				t.Fatalf("%s/%s must not contain a support line", name, locale)
			}
			if !strings.Contains(rendered.HTML, "email tự động") && locale == constants.LocaleVI {
				t.Fatalf("%s/%s missing automated footer", name, locale)
			}
			if !strings.Contains(rendered.HTML, "automated email") && locale == constants.LocaleEN {
				t.Fatalf("%s/%s missing automated footer", name, locale)
			}
			if locale == constants.LocaleVI {
				if !strings.Contains(rendered.HTML, "Xin chào,") {
					t.Fatalf("%s/%s missing greeting", name, locale)
				}
			} else if !strings.Contains(rendered.HTML, "Hi,") {
				t.Fatalf("%s/%s missing greeting", name, locale)
			}

			if name == AccountInvite {
				if !strings.Contains(rendered.HTML, "https://web.test/accept?token=abc") || !strings.Contains(rendered.Text, "https://web.test/accept?token=abc") {
					t.Fatalf("%s/%s missing invite URL", name, locale)
				}
				if !strings.Contains(rendered.HTML, "E2E Admin") || !strings.Contains(rendered.HTML, "E2E Branch A") {
					t.Fatalf("%s/%s missing inviter/branch", name, locale)
				}
				if locale == constants.LocaleVI && !strings.Contains(rendered.HTML, "72 giờ") {
					t.Fatalf("%s/%s invite expiry must be 72 giờ", name, locale)
				}
				if locale == constants.LocaleEN && !strings.Contains(rendered.HTML, "72 hours") {
					t.Fatalf("%s/%s invite expiry must be 72 hours", name, locale)
				}
			} else {
				if !strings.Contains(rendered.HTML, "<p><strong>123456</strong></p>") {
					t.Fatalf("%s/%s OTP must be on its own bold line", name, locale)
				}
				if locale == constants.LocaleVI && !strings.Contains(rendered.HTML, "15 phút") {
					t.Fatalf("%s/%s OTP expiry must be 15 phút", name, locale)
				}
				if locale == constants.LocaleEN && !strings.Contains(rendered.HTML, "15 minutes") {
					t.Fatalf("%s/%s OTP expiry must be 15 minutes", name, locale)
				}
			}
		}
	}
}

func TestRenderRegistrationUsesPresentContinuousReason(t *testing.T) {
	vi, err := Render(RegistrationOtp, constants.LocaleVI, Data{OTP: "123456", ExpiresInSeconds: 900})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(vi.HTML, "đang trong quá trình đăng ký") || strings.Contains(vi.HTML, "đã đăng ký") {
		t.Fatalf("registration reason must use present continuous: %q", vi.HTML)
	}
	en, err := Render(RegistrationOtp, constants.LocaleEN, Data{OTP: "123456", ExpiresInSeconds: 900})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(en.HTML, "you're registering") || strings.Contains(en.HTML, "you registered") {
		t.Fatalf("registration reason must use present continuous: %q", en.HTML)
	}
}

func TestRenderExpiryIsDerivedFromSeconds(t *testing.T) {
	oneMinute, err := Render(RegistrationOtp, constants.LocaleEN, Data{OTP: "123456", ExpiresInSeconds: 60})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(oneMinute.HTML, "1 minute") {
		t.Fatalf("60s should render 1 minute: %q", oneMinute.HTML)
	}
	twoHours, err := Render(AccountInvite, constants.LocaleVI, Data{
		ExpiresInSeconds: 7200,
		InviteURL:        "https://web.test/accept?token=abc",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(twoHours.HTML, "2 giờ") {
		t.Fatalf("7200s should render 2 giờ: %q", twoHours.HTML)
	}
}

func TestRenderRejectsMissingCredentialsAndUnknownTemplate(t *testing.T) {
	if _, err := Render("Unknown", constants.LocaleVI, Data{}); err == nil {
		t.Fatal("unknown template must fail")
	}
	if _, err := Render(RegistrationOtp, constants.LocaleVI, Data{}); err == nil {
		t.Fatal("OTP template must require an OTP and positive expiry")
	}
	if _, err := Render(AccountInvite, constants.LocaleVI, Data{ExpiresInSeconds: 3600}); err == nil {
		t.Fatal("invite template must require an invite URL")
	}
}
