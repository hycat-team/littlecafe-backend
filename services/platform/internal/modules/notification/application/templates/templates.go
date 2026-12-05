// Package templates renders the four Identity transactional emails in vi/en.
package templates

import (
	"bytes"
	"errors"
	"fmt"
	htmltemplate "html/template"
	"math"
	"strings"
	texttemplate "text/template"
	"time"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
)

const (
	RegistrationOtp   = "RegistrationOtp"
	ForgotPasswordOtp = "ForgotPasswordOtp"
	GoogleUnlinkOtp   = "GoogleUnlinkOtp"
	AccountInvite     = "AccountInvite"
)

// Data is the render input. OTP, InviteURL, inviter/role/branch are
// client-facing; OTP and InviteURL are short-lived credentials and are never
// logged.
type Data struct {
	OTP              string
	ExpiresAt        time.Time
	ExpiresInSeconds int
	InviteURL        string
	InviterName      string
	Role             string
	BranchName       string
}

// Rendered is one localized email.
type Rendered struct {
	Subject string
	HTML    string
	Text    string
}

type expiryUnit int

const (
	expiryMinutes expiryUnit = iota
	expiryHours
)

type definition struct {
	subjectVI string
	subjectEN string
	htmlVI    string
	htmlEN    string
	textVI    string
	textEN    string
	unit      expiryUnit
}

var definitions = map[string]definition{
	RegistrationOtp: {
		subjectVI: "Xác thực tài khoản LittleCafe",
		subjectEN: "Verify your LittleCafe account",
		unit:      expiryMinutes,
		htmlVI: `<!doctype html>
<html lang="vi">
<head>
  <meta charset="utf-8">
  <title>Xác thực tài khoản LittleCafe</title>
</head>
<body>
  <p>LittleCafe</p>
  <p>Xin chào,</p>
  <p>Bạn nhận được email này vì bạn đang trong quá trình đăng ký tài khoản LittleCafe.</p>
  <p>Mã xác thực của bạn là:</p>
  <p><strong>{{.OTP}}</strong></p>
  <p>Mã có hiệu lực trong {{.ExpiresIn}}. Nếu mã đã hết hạn, hãy yêu cầu mã mới.</p>
  <p>Không chia sẻ mã này với bất kỳ ai. Nếu bạn không yêu cầu mã, hãy bỏ qua email này.</p>
  <hr>
  <p>Đây là email tự động, vui lòng không trả lời.</p>
</body>
</html>`,
		htmlEN: `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Verify your LittleCafe account</title>
</head>
<body>
  <p>LittleCafe</p>
  <p>Hi,</p>
  <p>You're receiving this email because you're registering a LittleCafe account.</p>
  <p>Your verification code is:</p>
  <p><strong>{{.OTP}}</strong></p>
  <p>The code is valid for {{.ExpiresIn}}. If it has expired, request a new code.</p>
  <p>Do not share this code with anyone. If you didn't request it, you can ignore this email.</p>
  <hr>
  <p>This is an automated email; please do not reply.</p>
</body>
</html>`,
		textVI: `LittleCafe

Xin chào,
Bạn nhận được email này vì bạn đang trong quá trình đăng ký tài khoản LittleCafe.

Mã xác thực của bạn là:

{{.OTP}}

Mã có hiệu lực trong {{.ExpiresIn}}. Nếu mã đã hết hạn, hãy yêu cầu mã mới.

Không chia sẻ mã này với bất kỳ ai. Nếu bạn không yêu cầu mã, hãy bỏ qua email này.

--
Đây là email tự động, vui lòng không trả lời.`,
		textEN: `LittleCafe

Hi,
You're receiving this email because you're registering a LittleCafe account.

Your verification code is:

{{.OTP}}

The code is valid for {{.ExpiresIn}}. If it has expired, request a new code.

Do not share this code with anyone. If you didn't request it, you can ignore this email.

--
This is an automated email; please do not reply.`,
	},
	ForgotPasswordOtp: {
		subjectVI: "Đặt lại mật khẩu LittleCafe",
		subjectEN: "Reset your LittleCafe password",
		unit:      expiryMinutes,
		htmlVI: `<!doctype html>
<html lang="vi">
<head>
  <meta charset="utf-8">
  <title>Đặt lại mật khẩu LittleCafe</title>
</head>
<body>
  <p>LittleCafe</p>
  <p>Xin chào,</p>
  <p>Bạn nhận được email này vì có yêu cầu đặt lại mật khẩu cho tài khoản LittleCafe.</p>
  <p>Mã đặt lại mật khẩu của bạn là:</p>
  <p><strong>{{.OTP}}</strong></p>
  <p>Mã có hiệu lực trong {{.ExpiresIn}}. Nếu mã đã hết hạn, hãy yêu cầu mã mới.</p>
  <p>Không chia sẻ mã này với bất kỳ ai. Nếu bạn không yêu cầu đặt lại mật khẩu, hãy bỏ qua email này.</p>
  <hr>
  <p>Đây là email tự động, vui lòng không trả lời.</p>
</body>
</html>`,
		htmlEN: `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Reset your LittleCafe password</title>
</head>
<body>
  <p>LittleCafe</p>
  <p>Hi,</p>
  <p>You're receiving this email because a password reset was requested for your LittleCafe account.</p>
  <p>Your password reset code is:</p>
  <p><strong>{{.OTP}}</strong></p>
  <p>The code is valid for {{.ExpiresIn}}. If it has expired, request a new code.</p>
  <p>Do not share this code with anyone. If you didn't request a password reset, you can ignore this email.</p>
  <hr>
  <p>This is an automated email; please do not reply.</p>
</body>
</html>`,
		textVI: `LittleCafe

Xin chào,
Bạn nhận được email này vì có yêu cầu đặt lại mật khẩu cho tài khoản LittleCafe.

Mã đặt lại mật khẩu của bạn là:

{{.OTP}}

Mã có hiệu lực trong {{.ExpiresIn}}. Nếu mã đã hết hạn, hãy yêu cầu mã mới.

Không chia sẻ mã này với bất kỳ ai. Nếu bạn không yêu cầu đặt lại mật khẩu, hãy bỏ qua email này.

--
Đây là email tự động, vui lòng không trả lời.`,
		textEN: `LittleCafe

Hi,
You're receiving this email because a password reset was requested for your LittleCafe account.

Your password reset code is:

{{.OTP}}

The code is valid for {{.ExpiresIn}}. If it has expired, request a new code.

Do not share this code with anyone. If you didn't request a password reset, you can ignore this email.

--
This is an automated email; please do not reply.`,
	},
	GoogleUnlinkOtp: {
		subjectVI: "Xác nhận bỏ liên kết Google",
		subjectEN: "Confirm Google unlink",
		unit:      expiryMinutes,
		htmlVI: `<!doctype html>
<html lang="vi">
<head>
  <meta charset="utf-8">
  <title>Xác nhận bỏ liên kết Google</title>
</head>
<body>
  <p>LittleCafe</p>
  <p>Xin chào,</p>
  <p>Bạn nhận được email này vì có yêu cầu bỏ liên kết Google khỏi tài khoản LittleCafe.</p>
  <p>Mã xác nhận của bạn là:</p>
  <p><strong>{{.OTP}}</strong></p>
  <p>Mã có hiệu lực trong {{.ExpiresIn}}. Nếu mã đã hết hạn, hãy yêu cầu mã mới.</p>
  <p>Không chia sẻ mã này với bất kỳ ai. Nếu bạn không yêu cầu bỏ liên kết Google, hãy bỏ qua email này.</p>
  <hr>
  <p>Đây là email tự động, vui lòng không trả lời.</p>
</body>
</html>`,
		htmlEN: `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Confirm Google unlink</title>
</head>
<body>
  <p>LittleCafe</p>
  <p>Hi,</p>
  <p>You're receiving this email because a request was made to unlink Google from your LittleCafe account.</p>
  <p>Your confirmation code is:</p>
  <p><strong>{{.OTP}}</strong></p>
  <p>The code is valid for {{.ExpiresIn}}. If it has expired, request a new code.</p>
  <p>Do not share this code with anyone. If you didn't request the Google unlink, you can ignore this email.</p>
  <hr>
  <p>This is an automated email; please do not reply.</p>
</body>
</html>`,
		textVI: `LittleCafe

Xin chào,
Bạn nhận được email này vì có yêu cầu bỏ liên kết Google khỏi tài khoản LittleCafe.

Mã xác nhận của bạn là:

{{.OTP}}

Mã có hiệu lực trong {{.ExpiresIn}}. Nếu mã đã hết hạn, hãy yêu cầu mã mới.

Không chia sẻ mã này với bất kỳ ai. Nếu bạn không yêu cầu bỏ liên kết Google, hãy bỏ qua email này.

--
Đây là email tự động, vui lòng không trả lời.`,
		textEN: `LittleCafe

Hi,
You're receiving this email because a request was made to unlink Google from your LittleCafe account.

Your confirmation code is:

{{.OTP}}

The code is valid for {{.ExpiresIn}}. If it has expired, request a new code.

Do not share this code with anyone. If you didn't request the Google unlink, you can ignore this email.

--
This is an automated email; please do not reply.`,
	},
	AccountInvite: {
		subjectVI: "Lời mời tham gia LittleCafe",
		subjectEN: "You're invited to LittleCafe",
		unit:      expiryHours,
		htmlVI: `<!doctype html>
<html lang="vi">
<head>
  <meta charset="utf-8">
  <title>Lời mời tham gia LittleCafe</title>
</head>
<body>
  <p>LittleCafe</p>
  <p>Xin chào,</p>
  <p>Bạn nhận được email này vì bạn được mời tham gia LittleCafe.</p>
  <p>{{.InviterName}} đã mời bạn với vai trò {{.Role}} tại chi nhánh {{.BranchName}}.</p>
  <p>Nhấn vào liên kết bên dưới để chấp nhận lời mời:</p>
  <p><a href="{{.InviteURL}}">Chấp nhận lời mời</a></p>
  <p>Liên kết có hiệu lực trong {{.ExpiresIn}} và chỉ dùng một lần.</p>
  <p>Nếu bạn không mong đợi lời mời này, hãy bỏ qua email.</p>
  <hr>
  <p>Đây là email tự động, vui lòng không trả lời.</p>
</body>
</html>`,
		htmlEN: `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>You're invited to LittleCafe</title>
</head>
<body>
  <p>LittleCafe</p>
  <p>Hi,</p>
  <p>You're receiving this email because you were invited to join LittleCafe.</p>
  <p>{{.InviterName}} invited you as {{.Role}} at {{.BranchName}}.</p>
  <p>Click the link below to accept the invitation:</p>
  <p><a href="{{.InviteURL}}">Accept the invitation</a></p>
  <p>The link is valid for {{.ExpiresIn}} and can be used once.</p>
  <p>If you weren't expecting this invitation, you can ignore this email.</p>
  <hr>
  <p>This is an automated email; please do not reply.</p>
</body>
</html>`,
		textVI: `LittleCafe

Xin chào,
Bạn nhận được email này vì bạn được mời tham gia LittleCafe.

{{.InviterName}} đã mời bạn với vai trò {{.Role}} tại chi nhánh {{.BranchName}}.

Nhấn vào liên kết bên dưới để chấp nhận lời mời:

{{.InviteURL}}

Liên kết có hiệu lực trong {{.ExpiresIn}} và chỉ dùng một lần.

Nếu bạn không mong đợi lời mời này, hãy bỏ qua email.

--
Đây là email tự động, vui lòng không trả lời.`,
		textEN: `LittleCafe

Hi,
You're receiving this email because you were invited to join LittleCafe.

{{.InviterName}} invited you as {{.Role}} at {{.BranchName}}.

Click the link below to accept the invitation:

{{.InviteURL}}

The link is valid for {{.ExpiresIn}} and can be used once.

If you weren't expecting this invitation, you can ignore this email.

--
This is an automated email; please do not reply.`,
	},
}

// Render returns the localized subject, HTML body and text body. The expiry is
// rendered from ExpiresInSeconds; templates never hardcode 15 minutes or 72
// hours.
func Render(name string, locale constants.Locale, data Data) (Rendered, error) {
	def, ok := definitions[name]
	if !ok {
		return Rendered{}, fmt.Errorf("notification: unknown template %s", name)
	}
	if data.ExpiresInSeconds <= 0 {
		return Rendered{}, errors.New("notification: template expiry must be positive")
	}
	locale = normalizeLocale(locale)

	if name == AccountInvite {
		if strings.TrimSpace(data.InviteURL) == "" {
			return Rendered{}, errors.New("notification: invite URL is required")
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
		return Rendered{}, errors.New("notification: OTP is required")
	}

	renderData := struct {
		OTP         string
		ExpiresIn   string
		InviteURL   string
		InviterName string
		Role        string
		BranchName  string
	}{
		OTP:         data.OTP,
		ExpiresIn:   formatExpiry(data.ExpiresInSeconds, def.unit, locale),
		InviteURL:   strings.TrimSpace(data.InviteURL),
		InviterName: data.InviterName,
		Role:        data.Role,
		BranchName:  data.BranchName,
	}

	subject := def.subjectVI
	htmlBody := def.htmlVI
	textBody := def.textVI
	if locale == constants.LocaleEN {
		subject = def.subjectEN
		htmlBody = def.htmlEN
		textBody = def.textEN
	}

	htmlParsed, err := htmltemplate.New(name).Parse(htmlBody)
	if err != nil {
		return Rendered{}, err
	}
	var htmlBuf bytes.Buffer
	if err := htmlParsed.Execute(&htmlBuf, renderData); err != nil {
		return Rendered{}, err
	}

	textParsed, err := texttemplate.New(name).Parse(textBody)
	if err != nil {
		return Rendered{}, err
	}
	var textBuf bytes.Buffer
	if err := textParsed.Execute(&textBuf, renderData); err != nil {
		return Rendered{}, err
	}

	return Rendered{Subject: subject, HTML: htmlBuf.String(), Text: textBuf.String()}, nil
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
