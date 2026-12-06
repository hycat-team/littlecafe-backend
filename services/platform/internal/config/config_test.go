package config

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	sharedconfig "github.com/hycat-team/littlecafe-backend/shared/config"
)

func validPlatformConfig() *Config {
	return &Config{
		Notification: Notification{
			IdentityQueue:              "platform.notification.identity",
			IdentityDLQ:                "platform.notification.identity.dlq",
			IdentityGRPCAddress:        "localhost:9090",
			IdentityGRPCTimeoutSeconds: 5,
			EmailSendTimeoutSeconds:    10,
			WebBaseURL:                 "http://localhost:3000",
			AcceptInvitePath:           "/account-invites/accept",
		},
	}
}

func TestValidateNotificationPolicy(t *testing.T) {
	if err := validPlatformConfig().Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}

	tests := []struct {
		name   string
		mutate func(*Config)
		want   string
	}{
		{"identity queue", func(c *Config) { c.Notification.IdentityQueue = " " }, "notification.identity_queue"},
		{"identity dlq", func(c *Config) { c.Notification.IdentityDLQ = "" }, "notification.identity_dlq"},
		{"identity grpc timeout", func(c *Config) { c.Notification.IdentityGRPCTimeoutSeconds = 0 }, "notification.identity_grpc_timeout_seconds"},
		{"email send timeout", func(c *Config) { c.Notification.EmailSendTimeoutSeconds = -1 }, "notification.email_send_timeout_seconds"},
		{"web base url", func(c *Config) { c.Notification.WebBaseURL = "\t" }, "notification.web_base_url"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validPlatformConfig()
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

func TestLoadPlatformConfigMatchesYAML(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test file path")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", ".."))

	for _, key := range []string{
		"APP_MODE", "SERVER_ENV", "EMAIL_ENABLED", "BREVO_API_KEY", "EMAIL_SENDER_EMAIL",
		"IDENTITY_GRPC_ADDRESS", "NOTIFICATION_WEB_BASE_URL",
	} {
		t.Setenv(key, "")
	}
	t.Setenv("GATEWAY_INTERNAL_TOKEN", "test-gateway-token")
	t.Setenv("CONFIG_BASE", filepath.Join(root, "configs", "base.yaml"))
	t.Setenv("CONFIG_OVERLAY", filepath.Join(root, "configs", "platform.yaml"))

	cfg := &Config{}
	if err := sharedconfig.Load("platform", cfg); err != nil {
		t.Fatalf("Load platform config: %v", err)
	}

	if cfg.Notification.IdentityQueue != "platform.notification.identity" ||
		cfg.Notification.IdentityDLQ != "platform.notification.identity.dlq" {
		t.Fatalf("Notification queues = %q/%q", cfg.Notification.IdentityQueue, cfg.Notification.IdentityDLQ)
	}
	if cfg.Notification.IdentityGRPCAddress != "localhost:9090" {
		t.Fatalf("Notification.IdentityGRPCAddress = %q", cfg.Notification.IdentityGRPCAddress)
	}
	if cfg.Notification.IdentityGRPCTimeoutSeconds != 5 ||
		cfg.Notification.EmailSendTimeoutSeconds != 10 {
		t.Fatalf("Notification timeouts = %d/%d", cfg.Notification.IdentityGRPCTimeoutSeconds, cfg.Notification.EmailSendTimeoutSeconds)
	}
	if cfg.Notification.WebBaseURL != "http://localhost:3000" ||
		cfg.Notification.AcceptInvitePath != "/account-invites/accept" {
		t.Fatalf("Notification invite link = %q/%q", cfg.Notification.WebBaseURL, cfg.Notification.AcceptInvitePath)
	}
	if cfg.Email.SenderName != "LittleCafe" || cfg.Email.SenderEmail != "no-reply@littlecafe.kids" {
		t.Fatalf("Email sender = %q/%q", cfg.Email.SenderName, cfg.Email.SenderEmail)
	}
}
