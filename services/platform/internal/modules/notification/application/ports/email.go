package ports

import (
	"context"
	"time"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
)

// EmailMessage is one outbound email.
type EmailMessage struct {
	To       []string
	Subject  string
	HTMLBody string
	TextBody string
}

// EmailSender delivers email messages.
type EmailSender interface {
	Send(ctx context.Context, message EmailMessage) error
}

// EmailTemplateData is the localized input for one email template.
type EmailTemplateData struct {
	OTP              string
	ExpiresAt        time.Time
	ExpiresInSeconds int
	InviteURL        string
	InviterName      string
	Role             string
	BranchName       string
}

// RenderedEmail is a localized email ready for delivery.
type RenderedEmail struct {
	Subject string
	HTML    string
	Text    string
}

// EmailRenderer renders a localized email template.
type EmailRenderer interface {
	Render(name string, locale constants.Locale, data EmailTemplateData) (RenderedEmail, error)
}

// EmailProviderError classifies a sender failure for the retry policy.
type EmailProviderError interface {
	error
	Retryable() bool
}
