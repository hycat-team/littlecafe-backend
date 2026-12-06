// Package brevo implements the ports.EmailSender contract against the Brevo
// transactional email API.
package brevo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	platformconfig "github.com/hycat-team/littlecafe-backend/services/platform/internal/config"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/application/ports"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/logger"
	"go.uber.org/zap"
)

// SendError marks whether a provider failure is permanent (4xx except 429) or
// retryable (network, timeout, 429, 5xx).
type SendError struct {
	Err       error
	Permanent bool
}

func (e SendError) Error() string { return e.Err.Error() }
func (e SendError) Unwrap() error { return e.Err }

// Retryable reports whether the failure may succeed on retry.
func (e SendError) Retryable() bool { return !e.Permanent }

var _ ports.EmailProviderError = SendError{}

type Sender struct {
	cfg    *platformconfig.Config
	log    logger.Interface
	client *http.Client
}

func NewSender(cfg *platformconfig.Config, log logger.Interface) *Sender {
	timeout := time.Duration(cfg.Notification.EmailSendTimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &Sender{cfg: cfg, log: log, client: &http.Client{Timeout: timeout}}
}

func (s *Sender) Send(ctx context.Context, message ports.EmailMessage) error {
	if !s.cfg.Email.Enabled {
		s.log.Info("email sending disabled", zap.String("subject", message.Subject))
		return nil
	}
	recipients := make([]map[string]string, 0, len(message.To))
	for _, address := range message.To {
		recipients = append(recipients, map[string]string{"email": address})
	}
	payload := map[string]any{
		"sender":      map[string]string{"name": s.cfg.Email.SenderName, "email": s.cfg.Email.SenderEmail},
		"to":          recipients,
		"subject":     message.Subject,
		"htmlContent": message.HTMLBody,
		"textContent": message.TextBody,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return SendError{Err: err, Permanent: true}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.Email.Endpoint, bytes.NewReader(body))
	if err != nil {
		return SendError{Err: err, Permanent: true}
	}
	req.Header.Set("api-key", s.cfg.Email.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return SendError{Err: fmt.Errorf("brevo send: %w", err)}
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	permanent := resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests
	return SendError{Err: fmt.Errorf("brevo send: status %d", resp.StatusCode), Permanent: permanent}
}

var _ ports.EmailSender = (*Sender)(nil)
