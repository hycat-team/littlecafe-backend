package ports

// OTPGenerator creates a numeric one-time code with the configured length. The
// adapter uses a cryptographically secure source; the application layer only
// chooses the length from OTPPolicy.
type OTPGenerator interface {
	Generate(length int) (code string, err error)
}
