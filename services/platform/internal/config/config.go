// Package config holds the Platform service configuration: the shared
// sections plus the outbound email and notification settings owned by this
// service.
package config

import (
	"fmt"
	"log"
	"strings"

	sharedconfig "github.com/hycat-team/littlecafe-backend/shared/config"
)

// Config is the Platform service configuration.
type Config struct {
	sharedconfig.Config `mapstructure:",squash"`

	Email        Email        `mapstructure:"email"`
	Notification Notification `mapstructure:"notification"`
}

// Email holds outbound Brevo settings.
type Email struct {
	Enabled     bool   `mapstructure:"enabled"`
	Provider    string `mapstructure:"provider"`
	APIKey      string `mapstructure:"api_key"`
	Endpoint    string `mapstructure:"endpoint"`
	SenderName  string `mapstructure:"sender_name"`
	SenderEmail string `mapstructure:"sender_email"`
	ReplyTo     string `mapstructure:"reply_to"`
}

// Notification holds the Identity notification consumer, contact gRPC and
// invite-link settings.
type Notification struct {
	IdentityQueue              string `mapstructure:"identity_queue"`
	IdentityDLQ                string `mapstructure:"identity_dlq"`
	IdentityGRPCAddress        string `mapstructure:"identity_grpc_address"`
	IdentityGRPCTimeoutSeconds int    `mapstructure:"identity_grpc_timeout_seconds"`
	EmailSendTimeoutSeconds    int    `mapstructure:"email_send_timeout_seconds"`
	WebBaseURL                 string `mapstructure:"web_base_url"`
	AcceptInvitePath           string `mapstructure:"accept_invite_path"`
}

// Validate enforces the service-owned requirements that the shared config
// cannot know about.
func (c *Config) Validate() error {
	return c.validateNotification()
}

func (c *Config) validateNotification() error {
	if strings.TrimSpace(c.Notification.IdentityQueue) == "" {
		return fmt.Errorf("notification.identity_queue is required")
	}
	if strings.TrimSpace(c.Notification.IdentityDLQ) == "" {
		return fmt.Errorf("notification.identity_dlq is required")
	}
	if err := requirePositive("notification.identity_grpc_timeout_seconds", c.Notification.IdentityGRPCTimeoutSeconds); err != nil {
		return err
	}
	if err := requirePositive("notification.email_send_timeout_seconds", c.Notification.EmailSendTimeoutSeconds); err != nil {
		return err
	}
	if strings.TrimSpace(c.Notification.WebBaseURL) == "" {
		return fmt.Errorf("notification.web_base_url is required")
	}
	return nil
}

func requirePositive(name string, value int) error {
	if value <= 0 {
		return fmt.Errorf("%s must be positive (got %d)", name, value)
	}
	return nil
}

// Load reads configs/base.yaml merged with configs/platform.yaml.
func Load() *Config {
	cfg := &Config{}
	if err := sharedconfig.Load("platform", cfg); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}
	return cfg
}
