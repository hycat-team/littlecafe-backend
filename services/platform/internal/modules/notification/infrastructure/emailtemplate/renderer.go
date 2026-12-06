// Package emailtemplate renders the localized Identity transactional emails
// from embedded HTML and plain-text assets.
package emailtemplate

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	htmltemplate "html/template"
	"io/fs"
	"math"
	"strings"
	texttemplate "text/template"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
)

//go:embed html text
var contentFS embed.FS

// Renderer implements ports.EmailRenderer with the embedded templates.
type Renderer struct{}

// New returns the embedded-asset email renderer.
func New() *Renderer { return &Renderer{} }

var _ ports.EmailRenderer = (*Renderer)(nil)

type expiryUnit int

const (
	expiryMinutes expiryUnit = iota
	expiryHours
)

type definition struct {
	slug      string
	subjectVI string
	subjectEN string
	unit      expiryUnit
}

var definitions = map[string]definition{
	constants.TemplateRegistrationOTP: {
		slug:      "registration_otp",
		subjectVI: "Xác thực tài khoản LittleCafe",
		subjectEN: "Verify your LittleCafe account",
		unit:      expiryMinutes,
	},
	constants.TemplateForgotPasswordOTP: {
		slug:      "forgot_password_otp",
		subjectVI: "Đặt lại mật khẩu LittleCafe",
		subjectEN: "Reset your LittleCafe password",
		unit:      expiryMinutes,
	},
	constants.TemplateGoogleUnlinkOTP: {
		slug:      "google_unlink_otp",
		subjectVI: "Xác nhận hủy liên kết Google",
		subjectEN: "Confirm Google unlink",
		unit:      expiryMinutes,
	},
	constants.TemplateAccountInvite: {
		slug:      "account_invite",
		subjectVI: "Lời mời tham gia LittleCafe",
		subjectEN: "You're invited to LittleCafe",
		unit:      expiryHours,
	},
}

type templateData struct {
	Lang        string
	Title       string
	OTP         string
	ExpiresIn   string
	InviteURL   string
	InviterName string
	Role        string
	BranchName  string
}

// Render returns the localized subject, HTML body and text body. The expiry is
// rendered from ExpiresInSeconds; templates never hardcode 15 minutes or 72
// hours.
func (r *Renderer) Render(name string, locale constants.Locale, data ports.EmailTemplateData) (ports.RenderedEmail, error) {
	def, ok := definitions[name]
	if !ok {
		return ports.RenderedEmail{}, fmt.Errorf("notification: unknown template %s", name)
	}
	if data.ExpiresInSeconds <= 0 {
		return ports.RenderedEmail{}, errors.New("notification: template expiry must be positive")
	}
	locale = normalizeLocale(locale)

	if name == constants.TemplateAccountInvite {
		if strings.TrimSpace(data.InviteURL) == "" {
			return ports.RenderedEmail{}, errors.New("notification: invite URL is required")
		}
		if strings.TrimSpace(data.InviterName) == "" {
			data.InviterName = "LittleCafe"
		}
		if strings.TrimSpace(data.BranchName) == "" {
			data.BranchName = "LittleCafe"
		}
		if strings.TrimSpace(data.Role) == "" {
			data.Role = "STAFF"
		}
	} else if strings.TrimSpace(data.OTP) == "" {
		return ports.RenderedEmail{}, errors.New("notification: OTP is required")
	}

	subject := def.subject(locale)
	renderData := templateData{
		Lang:        string(locale),
		Title:       subject,
		OTP:         data.OTP,
		ExpiresIn:   formatExpiry(data.ExpiresInSeconds, def.unit, locale),
		InviteURL:   strings.TrimSpace(data.InviteURL),
		InviterName: data.InviterName,
		Role:        data.Role,
		BranchName:  data.BranchName,
	}

	htmlBody, err := renderHTML(def, locale, renderData)
	if err != nil {
		return ports.RenderedEmail{}, err
	}
	textBody, err := renderText(def, locale, renderData)
	if err != nil {
		return ports.RenderedEmail{}, err
	}
	return ports.RenderedEmail{Subject: subject, HTML: htmlBody, Text: textBody}, nil
}

func renderHTML(def definition, locale constants.Locale, data templateData) (string, error) {
	layout, err := readAsset("html/layout.html")
	if err != nil {
		return "", err
	}
	body, err := readAsset(fmt.Sprintf("html/%s/%s.html", locale, def.slug))
	if err != nil {
		return "", err
	}
	parsed, err := htmltemplate.New("layout").Parse(layout)
	if err != nil {
		return "", fmt.Errorf("notification: parse html layout: %w", err)
	}
	if _, err := parsed.Parse(body); err != nil {
		return "", fmt.Errorf("notification: parse html template %s/%s: %w", locale, def.slug, err)
	}
	var buf bytes.Buffer
	if err := parsed.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("notification: execute html template %s/%s: %w", locale, def.slug, err)
	}
	return buf.String(), nil
}

func renderText(def definition, locale constants.Locale, data templateData) (string, error) {
	layout, err := readAsset("text/layout.txt")
	if err != nil {
		return "", err
	}
	body, err := readAsset(fmt.Sprintf("text/%s/%s.txt", locale, def.slug))
	if err != nil {
		return "", err
	}
	parsed, err := texttemplate.New("layout").Parse(layout)
	if err != nil {
		return "", fmt.Errorf("notification: parse text layout: %w", err)
	}
	if _, err := parsed.Parse(body); err != nil {
		return "", fmt.Errorf("notification: parse text template %s/%s: %w", locale, def.slug, err)
	}
	var buf bytes.Buffer
	if err := parsed.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("notification: execute text template %s/%s: %w", locale, def.slug, err)
	}
	return buf.String(), nil
}

func readAsset(name string) (string, error) {
	raw, err := fs.ReadFile(contentFS, name)
	if err != nil {
		return "", fmt.Errorf("notification: read template %s: %w", name, err)
	}
	return string(raw), nil
}

func (d definition) subject(locale constants.Locale) string {
	if locale == constants.LocaleEN {
		return d.subjectEN
	}
	return d.subjectVI
}

func normalizeLocale(locale constants.Locale) constants.Locale {
	if locale == constants.LocaleEN {
		return constants.LocaleEN
	}
	return constants.LocaleVI
}

func formatExpiry(seconds int, unit expiryUnit, locale constants.Locale) string {
	if seconds <= 0 {
		seconds = 1
	}
	switch unit {
	case expiryHours:
		hours := int(math.Ceil(float64(seconds) / 3600))
		if locale == constants.LocaleEN {
			if hours == 1 {
				return "1 hour"
			}
			return fmt.Sprintf("%d hours", hours)
		}
		return fmt.Sprintf("%d giờ", hours)
	default:
		minutes := int(math.Ceil(float64(seconds) / 60))
		if locale == constants.LocaleEN {
			if minutes == 1 {
				return "1 minute"
			}
			return fmt.Sprintf("%d minutes", minutes)
		}
		return fmt.Sprintf("%d phút", minutes)
	}
}
