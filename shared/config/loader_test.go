package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type testServiceConfig struct {
	Config `mapstructure:",squash"`
	Google testGoogle `mapstructure:"google"`
}

type testGoogle struct {
	WebClientID string `mapstructure:"web_client_id"`
}

const validBaseConfig = `
app:
  mode: all
  env: development
server:
  port: 8080
  grpc_port: 9090
  frontend_origins: http://localhost:3000
database:
  host: localhost
  port: 5432
  name: littlecafe_commerce
  sslmode: disable
  timezone: Asia/Ho_Chi_Minh
jwt:
  algorithm: ES256
auth:
  internal_token: test-gateway-token
outbox:
  batch_size: 100
rate_limit:
  token_limit: 60
  tokens_per_period: 60
  replenishment_seconds: 60
`

func writeTempConfig(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func clearEnvOverrides(t *testing.T) {
	t.Helper()
	for _, key := range []string{"APP_MODE", "SERVER_ENV", "SERVER_PORT", "GRPC_PORT", "DB_MIGRATE_ON_START", "CONFIG_OVERLAY", "I18N_DEFAULT_LOCALE", "I18N_SUPPORTED_LOCALES"} {
		t.Setenv(key, "")
	}
}

func TestLoadMergesBaseAndOverlay(t *testing.T) {
	clearEnvOverrides(t)
	dir := t.TempDir()
	base := writeTempConfig(t, dir, "base.yaml", validBaseConfig)
	overlay := writeTempConfig(t, dir, "identity.yaml", "google:\n  web_client_id: ${TEST_GOOGLE_CLIENT_ID:-default-client}\n")

	t.Setenv("CONFIG_BASE", base)
	t.Setenv("CONFIG_OVERLAY", overlay)
	t.Setenv("TEST_GOOGLE_CLIENT_ID", "client-123")

	var cfg testServiceConfig
	if err := Load("identity", &cfg); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Google.WebClientID != "client-123" {
		t.Fatalf("WebClientID = %q, want env-expanded value", cfg.Google.WebClientID)
	}
	if cfg.Server.Port != 8080 {
		t.Fatalf("Server.Port = %d, want base value", cfg.Server.Port)
	}
	if cfg.Database.Name != "littlecafe_commerce" {
		t.Fatalf("Database.Name = %q", cfg.Database.Name)
	}
}

func TestLoadSkipsMissingDerivedOverlay(t *testing.T) {
	clearEnvOverrides(t)
	dir := t.TempDir()
	base := writeTempConfig(t, dir, "base.yaml", validBaseConfig)
	t.Setenv("CONFIG_BASE", base)

	cfg := &Config{}
	if err := Load("order", cfg); err != nil {
		t.Fatalf("Load must skip a missing derived overlay, got: %v", err)
	}
	if cfg.Server.Port != 8080 {
		t.Fatalf("Server.Port = %d, want base value", cfg.Server.Port)
	}
}

func TestLoadFailsOnMissingExplicitOverlay(t *testing.T) {
	clearEnvOverrides(t)
	dir := t.TempDir()
	base := writeTempConfig(t, dir, "base.yaml", validBaseConfig)
	t.Setenv("CONFIG_BASE", base)
	t.Setenv("CONFIG_OVERLAY", filepath.Join(dir, "missing.yaml"))

	cfg := &Config{}
	err := Load("order", cfg)
	if err == nil {
		t.Fatal("Load must fail when an explicit overlay is missing")
	}
	if !strings.Contains(err.Error(), "missing.yaml") {
		t.Fatalf("error should name the missing overlay, got: %v", err)
	}
}

func TestLoadRejectsUnknownKeys(t *testing.T) {
	clearEnvOverrides(t)
	dir := t.TempDir()
	base := writeTempConfig(t, dir, "base.yaml", validBaseConfig+"unknown_section:\n  value: 1\n")
	t.Setenv("CONFIG_BASE", base)

	cfg := &Config{}
	if err := Load("order", cfg); err == nil {
		t.Fatal("Load must reject unknown configuration keys")
	}
}

func TestLoadDefaultsI18n(t *testing.T) {
	clearEnvOverrides(t)
	dir := t.TempDir()
	base := writeTempConfig(t, dir, "base.yaml", validBaseConfig)
	t.Setenv("CONFIG_BASE", base)

	cfg := &Config{}
	if err := Load("order", cfg); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.I18n.DefaultLocale != "vi" {
		t.Fatalf("DefaultLocale = %q, want vi", cfg.I18n.DefaultLocale)
	}
	if cfg.I18n.SupportedLocales != "vi,en" {
		t.Fatalf("SupportedLocales = %q, want vi,en", cfg.I18n.SupportedLocales)
	}
}

func TestLoadRejectsUnsupportedLocale(t *testing.T) {
	clearEnvOverrides(t)
	dir := t.TempDir()
	base := writeTempConfig(t, dir, "base.yaml", validBaseConfig+"i18n:\n  default_locale: fr\n  supported_locales: vi,en\n")
	t.Setenv("CONFIG_BASE", base)

	cfg := &Config{}
	if err := Load("order", cfg); err == nil {
		t.Fatal("Load must reject an unsupported default locale")
	}
}

func TestLoadRejectsDefaultLocaleOutsideSupported(t *testing.T) {
	clearEnvOverrides(t)
	dir := t.TempDir()
	base := writeTempConfig(t, dir, "base.yaml", validBaseConfig+"i18n:\n  default_locale: en\n  supported_locales: vi\n")
	t.Setenv("CONFIG_BASE", base)

	cfg := &Config{}
	if err := Load("order", cfg); err == nil {
		t.Fatal("Load must reject a default locale that is not in supported_locales")
	}
}

func TestLoadRunsServiceValidator(t *testing.T) {
	clearEnvOverrides(t)
	dir := t.TempDir()
	base := writeTempConfig(t, dir, "base.yaml", validBaseConfig)
	t.Setenv("CONFIG_BASE", base)

	target := &validatingConfig{}
	err := Load("wallet", target)
	if !errors.Is(err, os.ErrInvalid) {
		t.Fatalf("service Validate must run, got: %v", err)
	}
}

type validatingConfig struct {
	Config `mapstructure:",squash"`
}

func (v *validatingConfig) Validate() error {
	return os.ErrInvalid
}

func TestSplitFrontendOrigins(t *testing.T) {
	got := splitFrontendOrigins(" https://a.example.com/ , ,http://localhost:3000, ")
	want := []string{"https://a.example.com", "http://localhost:3000"}
	if len(got) != len(want) {
		t.Fatalf("splitFrontendOrigins() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("splitFrontendOrigins()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestValidateRejectsWildcardOriginInProduction(t *testing.T) {
	cfg := &Config{}
	cfg.App.Mode = "all"
	cfg.App.Env = "production"
	cfg.Server.Port = 8080
	cfg.Server.FrontendOrigins = []string{"*"}
	cfg.Database.Host = "localhost"
	cfg.Database.Name = "littlecafe_commerce"
	cfg.Database.Port = 5432
	cfg.Jwt.Algorithm = "ES256"
	cfg.Jwt.PublicKeyFile = "/tmp/jwt-public.pem"
	cfg.Outbox.BatchSize = 1
	cfg.RateLimit.TokenLimit = 1
	cfg.RateLimit.TokensPerPeriod = 1
	cfg.RateLimit.ReplenishmentSeconds = 1

	if err := validateConfig(cfg); err == nil {
		t.Fatal("validateConfig must reject * in production")
	}
}
