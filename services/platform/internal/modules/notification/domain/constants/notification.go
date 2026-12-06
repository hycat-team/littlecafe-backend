// Package constants defines the notification enums stored in the Platform
// database. The string values mirror the check constraints on the
// notification schema.
package constants

// Channel is the delivery channel of a notification.
type Channel string

// ChannelEmail is the only supported delivery channel.
const ChannelEmail Channel = "EMAIL"

// Locale is the render locale of a notification.
type Locale string

const (
	LocaleVI Locale = "vi"
	LocaleEN Locale = "en"
)

// Status is the lifecycle state of a notification and its delivery attempts.
type Status string

const (
	StatusPending Status = "PENDING"
	StatusSent    Status = "SENT"
	StatusFailed  Status = "FAILED"
	StatusSkipped Status = "SKIPPED"
)

// Template is the notification template name persisted in notifications.template.
const (
	TemplateRegistrationOTP   = "RegistrationOtp"
	TemplateForgotPasswordOTP = "ForgotPasswordOtp"
	TemplateGoogleUnlinkOTP   = "GoogleUnlinkOtp"
	TemplateAccountInvite     = "AccountInvite"
)
