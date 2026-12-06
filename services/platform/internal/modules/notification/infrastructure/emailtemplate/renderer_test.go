package emailtemplate

import (
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
)

func TestRenderAllTemplatesInBothLocales(t *testing.T) {
	for _, name := range []string{
		constants.TemplateRegistrationOTP,
		constants.TemplateForgotPasswordOTP,
		constants.TemplateGoogleUnlinkOTP,
		constants.TemplateAccountInvite,
	} {
		for _, locale := range []constants.Locale{constants.LocaleVI, constants.LocaleEN} {
			seconds := 900
			if name == constants.TemplateAccountInvite {
				seconds = 72 * 3600
			}
			rendered, err := New().Render(name, locale, ports.EmailTemplateData{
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
			if strings.Contains(rendered.HTML, "support") || strings.Contains(rendered.Text, "support") {
				t.Fatalf("%s/%s must not contain a support line", name, locale)
			}
			if !strings.Contains(rendered.HTML, "text-align:center") ||
				!strings.Contains(rendered.HTML, "font-style:italic") ||
				!strings.Contains(rendered.HTML, "border-top:1px solid #d8e0f5") {
				t.Fatalf("%s/%s footer must be centered, italic and separated", name, locale)
			}
			for _, color := range []string{"#f7f9ff", "#d8e0f5", "#244fc4", "#1b2850", "#536187"} {
				if !strings.Contains(rendered.HTML, color) {
					t.Fatalf("%s/%s missing palette color %s", name, locale, color)
				}
			}
			if locale == constants.LocaleVI {
				if !strings.Contains(rendered.HTML, "email tự động") || !strings.Contains(rendered.Text, "email tự động") {
					t.Fatalf("%s/%s missing automated footer", name, locale)
				}
				if !strings.Contains(rendered.HTML, "Xin chào,") {
					t.Fatalf("%s/%s missing greeting", name, locale)
				}
			} else {
				if !strings.Contains(rendered.HTML, "automated email") || !strings.Contains(rendered.Text, "automated email") {
					t.Fatalf("%s/%s missing automated footer", name, locale)
				}
				if !strings.Contains(rendered.HTML, "Hi,") {
					t.Fatalf("%s/%s missing greeting", name, locale)
				}
			}

			if name == constants.TemplateAccountInvite {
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
				if !strings.Contains(rendered.HTML, ">123456<") ||
					!strings.Contains(rendered.HTML, "font-size:36px") ||
					!strings.Contains(rendered.HTML, "font-weight:700") {
					t.Fatalf("%s/%s OTP must be large and bold on its own line", name, locale)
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
	vi, err := New().Render(constants.TemplateRegistrationOTP, constants.LocaleVI, ports.EmailTemplateData{OTP: "123456", ExpiresInSeconds: 900})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(vi.HTML, "đang trong quá trình đăng ký") || strings.Contains(vi.HTML, "đã đăng ký") {
		t.Fatalf("registration reason must use present continuous: %q", vi.HTML)
	}
	en, err := New().Render(constants.TemplateRegistrationOTP, constants.LocaleEN, ports.EmailTemplateData{OTP: "123456", ExpiresInSeconds: 900})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(en.HTML, "you're registering") || strings.Contains(en.HTML, "you registered") {
		t.Fatalf("registration reason must use present continuous: %q", en.HTML)
	}
}

func TestRenderExpiryIsDerivedFromSeconds(t *testing.T) {
	oneMinute, err := New().Render(constants.TemplateRegistrationOTP, constants.LocaleEN, ports.EmailTemplateData{OTP: "123456", ExpiresInSeconds: 60})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(oneMinute.HTML, "1 minute") {
		t.Fatalf("60s should render 1 minute: %q", oneMinute.HTML)
	}
	twoHours, err := New().Render(constants.TemplateAccountInvite, constants.LocaleVI, ports.EmailTemplateData{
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
	if _, err := New().Render("Unknown", constants.LocaleVI, ports.EmailTemplateData{}); err == nil {
		t.Fatal("unknown template must fail")
	}
	if _, err := New().Render(constants.TemplateRegistrationOTP, constants.LocaleVI, ports.EmailTemplateData{}); err == nil {
		t.Fatal("OTP template must require an OTP and positive expiry")
	}
	if _, err := New().Render(constants.TemplateAccountInvite, constants.LocaleVI, ports.EmailTemplateData{ExpiresInSeconds: 3600}); err == nil {
		t.Fatal("invite template must require an invite URL")
	}
}

func TestRenderVietnameseCopy(t *testing.T) {
	unlink, err := New().Render(constants.TemplateGoogleUnlinkOTP, constants.LocaleVI, ports.EmailTemplateData{OTP: "123456", ExpiresInSeconds: 900})
	if err != nil {
		t.Fatal(err)
	}
	if unlink.Subject != "Xác nhận hủy liên kết Google" {
		t.Fatalf("google unlink subject = %q", unlink.Subject)
	}
	if !strings.Contains(unlink.HTML, "hủy liên kết Google") || strings.Contains(unlink.HTML, "bỏ liên kết Google") {
		t.Fatalf("google unlink html copy = %q", unlink.HTML)
	}
	if !strings.Contains(unlink.Text, "hủy liên kết Google") || strings.Contains(unlink.Text, "bỏ liên kết Google") {
		t.Fatalf("google unlink text copy = %q", unlink.Text)
	}

	invite, err := New().Render(constants.TemplateAccountInvite, constants.LocaleVI, ports.EmailTemplateData{
		ExpiresInSeconds: 72 * 3600,
		InviteURL:        "https://web.test/accept?token=abc",
	})
	if err != nil {
		t.Fatal(err)
	}
	const sentence = "Nếu bạn không nhận ra lời mời này, bạn có thể bỏ qua email này."
	if !strings.Contains(invite.HTML, sentence) || strings.Contains(invite.HTML, "không mong đợi lời mời này") {
		t.Fatalf("invite html copy = %q", invite.HTML)
	}
	if !strings.Contains(invite.Text, sentence) || strings.Contains(invite.Text, "không mong đợi lời mời này") {
		t.Fatalf("invite text copy = %q", invite.Text)
	}
}

func TestEmbeddedTemplateFilesExist(t *testing.T) {
	paths := []string{"html/layout.html", "text/layout.txt"}
	for name, def := range definitions {
		if strings.TrimSpace(def.slug) == "" {
			t.Errorf("%s has an empty slug", name)
		}
		for _, locale := range []constants.Locale{constants.LocaleVI, constants.LocaleEN} {
			paths = append(paths,
				fmt.Sprintf("html/%s/%s.html", locale, def.slug),
				fmt.Sprintf("text/%s/%s.txt", locale, def.slug),
			)
		}
	}
	for _, path := range paths {
		if _, err := fs.ReadFile(contentFS, path); err != nil {
			t.Errorf("embedded template %s: %v", path, err)
		}
	}
}
