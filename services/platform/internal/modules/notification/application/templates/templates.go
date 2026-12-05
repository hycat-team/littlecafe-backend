// Package templates renders the four Identity transactional emails in vi/en.
package templates

import (
	"bytes"
	"html/template"
	"strings"
	"time"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
)

const (
	RegistrationOtp   = "RegistrationOtp"
	ForgotPasswordOtp = "ForgotPasswordOtp"
	GoogleUnlinkOtp   = "GoogleUnlinkOtp"
	AccountInvite     = "AccountInvite"
)

// Data is the render input. OTP and InviteURL are short-lived credentials; they
// are never logged.
type Data struct {
	OTP       string
	ExpiresAt time.Time
	InviteURL string
}

type definition struct {
	subjectVI string
	subjectEN string
	body      string
}

var definitions = map[string]definition{
	RegistrationOtp: {
		subjectVI: "Xác thực tài khoản LittleCafe",
		subjectEN: "Verify your LittleCafe account",
		body: `<!doctype html><html><body style="font-family:sans-serif">
<h2>{{if eq .Locale "vi"}}Xác thực tài khoản{{else}}Verify your account{{end}}</h2>
<p>{{if eq .Locale "vi"}}Mã OTP của bạn là{{else}}Your OTP is{{end}} <strong style="font-size:24px">{{.OTP}}</strong></p>
<p>{{if eq .Locale "vi"}}Mã có hiệu lực đến{{else}}Valid until{{end}} {{.ExpiresAt}}</p>
</body></html>`,
	},
	ForgotPasswordOtp: {
		subjectVI: "Đặt lại mật khẩu LittleCafe",
		subjectEN: "Reset your LittleCafe password",
		body: `<!doctype html><html><body style="font-family:sans-serif">
<h2>{{if eq .Locale "vi"}}Đặt lại mật khẩu{{else}}Reset password{{end}}</h2>
<p>{{if eq .Locale "vi"}}Mã OTP của bạn là{{else}}Your OTP is{{end}} <strong style="font-size:24px">{{.OTP}}</strong></p>
<p>{{if eq .Locale "vi"}}Mã có hiệu lực đến{{else}}Valid until{{end}} {{.ExpiresAt}}</p>
</body></html>`,
	},
	GoogleUnlinkOtp: {
		subjectVI: "Xác nhận bỏ liên kết Google",
		subjectEN: "Confirm Google unlink",
		body: `<!doctype html><html><body style="font-family:sans-serif">
<h2>{{if eq .Locale "vi"}}Bỏ liên kết Google{{else}}Unlink Google{{end}}</h2>
<p>{{if eq .Locale "vi"}}Mã OTP của bạn là{{else}}Your OTP is{{end}} <strong style="font-size:24px">{{.OTP}}</strong></p>
<p>{{if eq .Locale "vi"}}Mã có hiệu lực đến{{else}}Valid until{{end}} {{.ExpiresAt}}</p>
</body></html>`,
	},
	AccountInvite: {
		subjectVI: "Lời mời tham gia LittleCafe",
		subjectEN: "You are invited to LittleCafe",
		body: `<!doctype html><html><body style="font-family:sans-serif">
<h2>{{if eq .Locale "vi"}}Lời mời tham gia{{else}}You are invited{{end}}</h2>
<p><a href="{{.InviteURL}}">{{if eq .Locale "vi"}}Chấp nhận lời mời{{else}}Accept the invite{{end}}</a></p>
<p>{{if eq .Locale "vi"}}Liên kết có hiệu lực đến{{else}}Valid until{{end}} {{.ExpiresAt}}</p>
</body></html>`,
	},
}

// Render returns the localized subject and HTML body for the template.
func Render(name string, locale constants.Locale, data Data) (string, string, error) {
	def, ok := definitions[name]
	if !ok {
		return "", "", templateErr(name)
	}
	loc := "vi"
	if locale == constants.LocaleEN {
		loc = "en"
	}
	subject := def.subjectVI
	if loc == "en" {
		subject = def.subjectEN
	}
	parsed, err := template.New(name).Parse(def.body)
	if err != nil {
		return "", "", err
	}
	var buf bytes.Buffer
	if err := parsed.Execute(&buf, struct {
		Locale    string
		OTP       string
		ExpiresAt string
		InviteURL string
	}{
		Locale:    loc,
		OTP:       data.OTP,
		ExpiresAt: data.ExpiresAt.UTC().Format("2006-01-02 15:04 UTC"),
		InviteURL: strings.TrimSpace(data.InviteURL),
	}); err != nil {
		return "", "", err
	}
	return subject, buf.String(), nil
}

type templateErr string

func (e templateErr) Error() string { return "notification: unknown template " + string(e) }
