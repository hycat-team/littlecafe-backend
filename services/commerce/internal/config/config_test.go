package config

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	sharedconfig "github.com/hycat-team/littlecafe-backend/shared/config"
)

func validCommerceConfig() *Config {
	return &Config{
		Config: sharedconfig.Config{
			App: sharedconfig.App{Env: "development"},
			Jwt: sharedconfig.Jwt{Algorithm: "ES256"},
		},
		Google: Google{RedirectURIAllowlistRaw: "http://localhost:3000"},
		Identity: Identity{
			AccessTokenTTLSeconds:    900,
			RefreshTokenTTLSeconds:   2592000,
			AuthStateCacheTTLSeconds: 3600,
			OTP: IdentityOTP{
				Length:                6,
				TTLSeconds:            900,
				ResendCooldownSeconds: 60,
				MaxAttempts:           5,
			},
			Registration:  IdentityRegistration{TTLSeconds: 900},
			PasswordReset: IdentityPasswordReset{TokenTTLSeconds: 900},
			Invite: IdentityInvite{
				AccountTTLHours:              72,
				AccountResendCooldownSeconds: 60,
				GuardianTTLHours:             48,
			},
			Cookie: IdentityCookie{
				AccessName:  "access_token",
				RefreshName: "refresh_token",
				RefreshPath: "/api/v1/identity/auth",
				Secure:      true,
				SameSite:    "Lax",
			},
		},
	}
}

func TestValidatePrivateKeyByEnvironment(t *testing.T) {
	tests := []struct {
		name    string
		env     string
		key     string
		wantErr bool
	}{
		{name: "production without key", env: "production", key: "", wantErr: true},
		{name: "production with key", env: "production", key: "/run/littlecafe/certs/jwt-private.pem", wantErr: false},
		{name: "development without key", env: "development", key: "", wantErr: false},
		{name: "development with key", env: "development", key: "/tmp/jwt-private.pem", wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validCommerceConfig()
			cfg.App.Env = tt.env
			cfg.Signing.PrivateKeyFile = tt.key

			err := cfg.Validate()
			if tt.wantErr && err == nil {
				t.Fatal("Validate() must fail when the production private key is missing")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestValidateIdentityPolicy(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Config)
		want   string
	}{
		{"access ttl", func(c *Config) { c.Identity.AccessTokenTTLSeconds = 0 }, "identity.access_token_ttl_seconds"},
		{"refresh ttl", func(c *Config) { c.Identity.RefreshTokenTTLSeconds = -1 }, "identity.refresh_token_ttl_seconds"},
		{"auth state ttl", func(c *Config) { c.Identity.AuthStateCacheTTLSeconds = 0 }, "identity.auth_state_cache_ttl_seconds"},
		{"otp length", func(c *Config) { c.Identity.OTP.Length = 5 }, "identity.otp.length"},
		{"otp ttl", func(c *Config) { c.Identity.OTP.TTLSeconds = 0 }, "identity.otp.ttl_seconds"},
		{"otp cooldown", func(c *Config) { c.Identity.OTP.ResendCooldownSeconds = 0 }, "identity.otp.resend_cooldown_seconds"},
		{"otp attempts", func(c *Config) { c.Identity.OTP.MaxAttempts = 0 }, "identity.otp.max_attempts"},
		{"registration ttl", func(c *Config) { c.Identity.Registration.TTLSeconds = 0 }, "identity.registration.ttl_seconds"},
		{"reset ttl", func(c *Config) { c.Identity.PasswordReset.TokenTTLSeconds = 0 }, "identity.password_reset.token_ttl_seconds"},
		{"account invite ttl", func(c *Config) { c.Identity.Invite.AccountTTLHours = 0 }, "identity.invite.account_ttl_hours"},
		{"account invite cooldown", func(c *Config) { c.Identity.Invite.AccountResendCooldownSeconds = 0 }, "identity.invite.account_resend_cooldown_seconds"},
		{"guardian invite ttl", func(c *Config) { c.Identity.Invite.GuardianTTLHours = 0 }, "identity.invite.guardian_ttl_hours"},
		{"access cookie name", func(c *Config) { c.Identity.Cookie.AccessName = "" }, "identity.cookie.access_name"},
		{"refresh cookie name", func(c *Config) { c.Identity.Cookie.RefreshName = " " }, "identity.cookie.refresh_name"},
		{"refresh cookie path", func(c *Config) { c.Identity.Cookie.RefreshPath = "auth" }, "identity.cookie.refresh_path"},
		{"cookie same site", func(c *Config) { c.Identity.Cookie.SameSite = "sometimes" }, "identity.cookie.same_site"},
		{"cookie secure production", func(c *Config) {
			c.App.Env = "production"
			c.Signing.PrivateKeyFile = "/tmp/key.pem"
			c.Identity.Cookie.Secure = false
		}, "identity.cookie.secure"},
		{"google allowlist required", func(c *Config) {
			c.Google.WebClientID = "client-id"
			c.Google.RedirectURIAllowlistRaw = ""
		}, "google.redirect_uri_allowlist"},
		{"google allowlist invalid", func(c *Config) {
			c.Google.RedirectURIAllowlistRaw = "not-a-uri"
		}, "invalid absolute URI"},
		{"google allowlist scheme", func(c *Config) {
			c.Google.RedirectURIAllowlistRaw = "ftp://example.com/callback"
		}, "must use http or https"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validCommerceConfig()
			tt.mutate(cfg)

			err := cfg.Validate()
			if err == nil {
				t.Fatalf("Validate() must reject %s", tt.name)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() = %v, want an error containing %q", err, tt.want)
			}
		})
	}
}

func TestSplitRedirectURIAllowlist(t *testing.T) {
	got := SplitRedirectURIAllowlist(" http://localhost:3000 , ,https://app.example.com/auth/google/callback, ")
	want := []string{"http://localhost:3000", "https://app.example.com/auth/google/callback"}
	if len(got) != len(want) {
		t.Fatalf("SplitRedirectURIAllowlist() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("SplitRedirectURIAllowlist()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if empty := SplitRedirectURIAllowlist(" , "); len(empty) != 0 {
		t.Fatalf("SplitRedirectURIAllowlist() = %v, want an empty slice", empty)
	}
}

func TestLoadCommerceConfigMatchesYAML(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test file path")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", ".."))

	for _, key := range []string{
		"APP_MODE", "SERVER_ENV", "JWT_ISSUER", "JWT_AUDIENCE",
		"GOOGLE_WEB_CLIENT_ID", "GOOGLE_WEB_CLIENT_SECRET", "GOOGLE_REDIRECT_URI_ALLOWLIST",
		"IDENTITY_ACCESS_TOKEN_TTL_SECONDS", "IDENTITY_REFRESH_TOKEN_TTL_SECONDS",
		"IDENTITY_AUTH_STATE_CACHE_TTL_SECONDS", "IDENTITY_OTP_TTL_SECONDS",
		"IDENTITY_OTP_RESEND_COOLDOWN_SECONDS", "IDENTITY_REGISTRATION_TTL_SECONDS",
		"IDENTITY_RESET_TOKEN_TTL_SECONDS", "IDENTITY_ACCOUNT_INVITE_TTL_HOURS",
		"IDENTITY_ACCOUNT_INVITE_RESEND_COOLDOWN_SECONDS", "IDENTITY_GUARDIAN_INVITE_TTL_HOURS",
		"IDENTITY_COOKIE_SECURE", "IDENTITY_COOKIE_DOMAIN",
	} {
		t.Setenv(key, "")
	}
	t.Setenv("CONFIG_BASE", filepath.Join(root, "configs", "base.yaml"))
	t.Setenv("CONFIG_OVERLAY", filepath.Join(root, "configs", "commerce.yaml"))

	cfg := &Config{}
	if err := sharedconfig.Load("commerce", cfg); err != nil {
		t.Fatalf("Load commerce config: %v", err)
	}

	if cfg.Jwt.Issuer != "littlecafe" || cfg.Jwt.Audience != "littlecafe-api" {
		t.Fatalf("Jwt = %+v, want the base.yaml issuer/audience", cfg.Jwt)
	}
	if cfg.Identity.AccessTokenTTLSeconds != 900 ||
		cfg.Identity.RefreshTokenTTLSeconds != 2592000 ||
		cfg.Identity.AuthStateCacheTTLSeconds != 3600 {
		t.Fatalf("Identity TTLs = %+v", cfg.Identity)
	}
	if cfg.Identity.OTP.Length != 6 || cfg.Identity.OTP.TTLSeconds != 900 ||
		cfg.Identity.OTP.ResendCooldownSeconds != 60 || cfg.Identity.OTP.MaxAttempts != 5 {
		t.Fatalf("Identity OTP = %+v", cfg.Identity.OTP)
	}
	if cfg.Identity.Registration.TTLSeconds != 900 || cfg.Identity.PasswordReset.TokenTTLSeconds != 900 {
		t.Fatalf("Identity registration/reset = %+v/%+v", cfg.Identity.Registration, cfg.Identity.PasswordReset)
	}
	if cfg.Identity.Invite.AccountTTLHours != 72 ||
		cfg.Identity.Invite.AccountResendCooldownSeconds != 60 ||
		cfg.Identity.Invite.GuardianTTLHours != 48 {
		t.Fatalf("Identity invite = %+v", cfg.Identity.Invite)
	}
	if cfg.Identity.Cookie.AccessName != "access_token" ||
		cfg.Identity.Cookie.RefreshName != "refresh_token" ||
		cfg.Identity.Cookie.RefreshPath != "/api/v1/identity/auth" ||
		!cfg.Identity.Cookie.Secure || cfg.Identity.Cookie.SameSite != "Lax" {
		t.Fatalf("Identity cookie = %+v", cfg.Identity.Cookie)
	}
	if len(cfg.Google.RedirectURIAllowlist) != 1 || cfg.Google.RedirectURIAllowlist[0] != "http://localhost:3000" {
		t.Fatalf("Google.RedirectURIAllowlist = %v", cfg.Google.RedirectURIAllowlist)
	}
}
