// Package config holds the Commerce service configuration: the shared sections
// plus the Google OAuth client and the ES256 signing key owned by this service.
package config

import (
	"fmt"
	"log"
	"net/url"
	"strings"

	sharedconfig "github.com/hycat-team/littlecafe-backend/shared/config"
)

// Config is the Commerce service configuration.
type Config struct {
	sharedconfig.Config `mapstructure:",squash"`

	Google   Google   `mapstructure:"google"`
	Signing  Signing  `mapstructure:"signing"`
	Payment  Payment  `mapstructure:"payment"`
	Identity Identity `mapstructure:"identity"`
}

// Payment holds the payment provider adapter settings (payOS collection and
// the feature-gated payout path).
type Payment struct {
	Provider           string `mapstructure:"provider"`
	ClientID           string `mapstructure:"client_id"`
	APIKey             string `mapstructure:"api_key"`
	ChecksumKey        string `mapstructure:"checksum_key"`
	ReturnURL          string `mapstructure:"return_url"`
	CancelURL          string `mapstructure:"cancel_url"`
	WebhookURL         string `mapstructure:"webhook_url"`
	PayoutEnabled      bool   `mapstructure:"payout_enabled"`
	ExpiredMinutes     int    `mapstructure:"expired_minutes"`
	ReconciliationCron string `mapstructure:"reconciliation_cron"`
}

// Google holds the Google OAuth/OIDC client settings.
type Google struct {
	WebClientID     string `mapstructure:"web_client_id"`
	WebClientSecret string `mapstructure:"web_client_secret"`
	RedirectURI     string `mapstructure:"redirect_uri"`
	// RedirectURIAllowlistRaw is the comma-separated exact redirect URIs
	// accepted by the BFF exchange flow. Use RedirectURIAllowlist after load.
	RedirectURIAllowlistRaw string `mapstructure:"redirect_uri_allowlist"`
	// RedirectURIAllowlist is derived from RedirectURIAllowlistRaw after load
	// (trimmed, empty entries dropped). It is not mapped from YAML/env.
	RedirectURIAllowlist []string `mapstructure:"-"`
	StateTTLMinutes      int      `mapstructure:"state_ttl_minutes"`
}

// Signing holds the ES256 private key owned by this service.
type Signing struct {
	PrivateKeyFile string `mapstructure:"private_key_file"`
}

// Identity holds the Identity module's token, OTP, invite and cookie policy.
type Identity struct {
	AccessTokenTTLSeconds    int                   `mapstructure:"access_token_ttl_seconds"`
	RefreshTokenTTLSeconds   int                   `mapstructure:"refresh_token_ttl_seconds"`
	AuthStateCacheTTLSeconds int                   `mapstructure:"auth_state_cache_ttl_seconds"`
	OTP                      IdentityOTP           `mapstructure:"otp"`
	Registration             IdentityRegistration  `mapstructure:"registration"`
	PasswordReset            IdentityPasswordReset `mapstructure:"password_reset"`
	Invite                   IdentityInvite        `mapstructure:"invite"`
	Cookie                   IdentityCookie        `mapstructure:"cookie"`
}

// IdentityOTP holds the shared OTP policy for every Identity OTP purpose.
type IdentityOTP struct {
	Length                int `mapstructure:"length"`
	TTLSeconds            int `mapstructure:"ttl_seconds"`
	ResendCooldownSeconds int `mapstructure:"resend_cooldown_seconds"`
	MaxAttempts           int `mapstructure:"max_attempts"`
}

// IdentityRegistration holds the pending-registration retention policy.
type IdentityRegistration struct {
	TTLSeconds int `mapstructure:"ttl_seconds"`
}

// IdentityPasswordReset holds the one-time reset-token retention policy.
type IdentityPasswordReset struct {
	TokenTTLSeconds int `mapstructure:"token_ttl_seconds"`
}

// IdentityInvite holds the Staff/Manager and Guardian invite policies.
type IdentityInvite struct {
	AccountTTLHours              int `mapstructure:"account_ttl_hours"`
	AccountResendCooldownSeconds int `mapstructure:"account_resend_cooldown_seconds"`
	GuardianTTLHours             int `mapstructure:"guardian_ttl_hours"`
}

// IdentityCookie holds the server-side session cookie settings. The browser and
// mobile clients never receive the refresh credential directly; the BFF keeps
// it server-side.
type IdentityCookie struct {
	AccessName  string `mapstructure:"access_name"`
	RefreshName string `mapstructure:"refresh_name"`
	RefreshPath string `mapstructure:"refresh_path"`
	Secure      bool   `mapstructure:"secure"`
	SameSite    string `mapstructure:"same_site"`
	Domain      string `mapstructure:"domain"`
}

// Validate enforces the service-owned requirements that the shared config
// cannot know about.
func (c *Config) Validate() error {
	if sharedconfig.IsProductionEnv(c.App.Env) && strings.TrimSpace(c.Signing.PrivateKeyFile) == "" {
		return fmt.Errorf("signing.private_key_file is required in production")
	}
	if err := c.validateGoogle(); err != nil {
		return err
	}
	if err := c.validateIdentity(); err != nil {
		return err
	}
	return nil
}

func (c *Config) validateGoogle() error {
	c.Google.RedirectURIAllowlist = SplitRedirectURIAllowlist(c.Google.RedirectURIAllowlistRaw)

	clientConfigured := strings.TrimSpace(c.Google.WebClientID) != "" ||
		strings.TrimSpace(c.Google.WebClientSecret) != ""
	if clientConfigured && len(c.Google.RedirectURIAllowlist) == 0 {
		return fmt.Errorf("google.redirect_uri_allowlist is required when a Google web client is configured")
	}
	for _, raw := range c.Google.RedirectURIAllowlist {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return fmt.Errorf("google.redirect_uri_allowlist contains an invalid absolute URI %q", raw)
		}
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return fmt.Errorf("google.redirect_uri_allowlist must use http or https (got %q)", raw)
		}
	}
	return nil
}

func (c *Config) validateIdentity() error {
	if err := requirePositive("identity.access_token_ttl_seconds", c.Identity.AccessTokenTTLSeconds); err != nil {
		return err
	}
	if err := requirePositive("identity.refresh_token_ttl_seconds", c.Identity.RefreshTokenTTLSeconds); err != nil {
		return err
	}
	if err := requirePositive("identity.auth_state_cache_ttl_seconds", c.Identity.AuthStateCacheTTLSeconds); err != nil {
		return err
	}
	if c.Identity.OTP.Length != 6 {
		return fmt.Errorf("identity.otp.length must be 6 (got %d)", c.Identity.OTP.Length)
	}
	if err := requirePositive("identity.otp.ttl_seconds", c.Identity.OTP.TTLSeconds); err != nil {
		return err
	}
	if err := requirePositive("identity.otp.resend_cooldown_seconds", c.Identity.OTP.ResendCooldownSeconds); err != nil {
		return err
	}
	if err := requirePositive("identity.otp.max_attempts", c.Identity.OTP.MaxAttempts); err != nil {
		return err
	}
	if err := requirePositive("identity.registration.ttl_seconds", c.Identity.Registration.TTLSeconds); err != nil {
		return err
	}
	if err := requirePositive("identity.password_reset.token_ttl_seconds", c.Identity.PasswordReset.TokenTTLSeconds); err != nil {
		return err
	}
	if err := requirePositive("identity.invite.account_ttl_hours", c.Identity.Invite.AccountTTLHours); err != nil {
		return err
	}
	if err := requirePositive("identity.invite.account_resend_cooldown_seconds", c.Identity.Invite.AccountResendCooldownSeconds); err != nil {
		return err
	}
	if err := requirePositive("identity.invite.guardian_ttl_hours", c.Identity.Invite.GuardianTTLHours); err != nil {
		return err
	}

	if !validCookieName(c.Identity.Cookie.AccessName) {
		return fmt.Errorf("identity.cookie.access_name is not a valid cookie name")
	}
	if !validCookieName(c.Identity.Cookie.RefreshName) {
		return fmt.Errorf("identity.cookie.refresh_name is not a valid cookie name")
	}
	if !validCookiePath(c.Identity.Cookie.RefreshPath) {
		return fmt.Errorf("identity.cookie.refresh_path must start with / and contain no whitespace")
	}
	switch strings.ToLower(strings.TrimSpace(c.Identity.Cookie.SameSite)) {
	case "", "lax", "strict", "none":
	default:
		return fmt.Errorf("identity.cookie.same_site must be Lax, Strict or None (got %q)", c.Identity.Cookie.SameSite)
	}
	if sharedconfig.IsProductionEnv(c.App.Env) && !c.Identity.Cookie.Secure {
		return fmt.Errorf("identity.cookie.secure is required in production")
	}
	return nil
}

// SplitRedirectURIAllowlist splits, trims and drops empty entries from the
// comma-separated GOOGLE_REDIRECT_URI_ALLOWLIST value. It preserves order and
// duplicate entries so configuration mistakes stay visible to validation.
func SplitRedirectURIAllowlist(raw string) []string {
	parts := strings.Split(raw, ",")
	allowlist := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			allowlist = append(allowlist, trimmed)
		}
	}
	return allowlist
}

func requirePositive(name string, value int) error {
	if value <= 0 {
		return fmt.Errorf("%s must be positive (got %d)", name, value)
	}
	return nil
}

func validCookieName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	for _, r := range name {
		if r <= 0x20 || r >= 0x7f || strings.ContainsRune("()<>@,;:\\\"/[]?={}", r) {
			return false
		}
	}
	return true
}

func validCookiePath(path string) bool {
	path = strings.TrimSpace(path)
	return strings.HasPrefix(path, "/") && !strings.ContainsAny(path, " \t\r\n")
}

// Load reads configs/base.yaml merged with configs/commerce.yaml.
func Load() *Config {
	cfg := &Config{}
	if err := sharedconfig.Load("commerce", cfg); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}
	return cfg
}
