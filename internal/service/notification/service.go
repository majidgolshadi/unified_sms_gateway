package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/smtp"
	"unified_sms_gateway/internal/config"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/service"

	"github.com/google/uuid"
)

type Service struct {
	smtp       config.SMTPConfig
	httpClient *http.Client
	logger     *slog.Logger
}

func New(smtpCfg config.SMTPConfig, httpClient *http.Client, logger *slog.Logger) service.NotificationService {
	return &Service{
		smtp:       smtpCfg,
		httpClient: httpClient,
		logger:     logger,
	}
}

func (s *Service) SendCreditAlert(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID, snapshot *domain.CreditSnapshot, threshold *domain.CreditThreshold) error {
	subject := fmt.Sprintf("[USOP] Credit alert for provider %s", providerID)
	body := fmt.Sprintf("Provider %s balance is %.2f %s (warn threshold: %.2f, critical: %.2f)",
		providerID, snapshot.Balance, snapshot.Currency, threshold.WarnAt, threshold.CriticalAt)

	if threshold.NotifyEmail != "" {
		if err := s.sendEmail(threshold.NotifyEmail, subject, body); err != nil {
			s.logger.Warn("notification: email failed", "error", err)
		}
	}
	if threshold.NotifyURL != "" {
		payload := map[string]any{
			"event":       "credit_alert",
			"tenant_id":   tenantID,
			"provider_id": providerID,
			"balance":     snapshot.Balance,
			"currency":    snapshot.Currency,
			"warn_at":     threshold.WarnAt,
			"critical_at": threshold.CriticalAt,
		}
		if err := s.sendWebhook(ctx, threshold.NotifyURL, payload); err != nil {
			s.logger.Warn("notification: webhook failed", "error", err)
		}
	}
	return nil
}

func (s *Service) SendProviderIncidentAlert(ctx context.Context, tenantID uuid.UUID, incident *domain.ProviderIncident) error {
	s.logger.Warn("provider incident", "tenant", tenantID, "incident", incident.Description)
	return nil
}

func (s *Service) SendAllProvidersDownAlert(ctx context.Context, tenantID uuid.UUID) error {
	s.logger.Error("all providers down", "tenant", tenantID)
	return nil
}

func (s *Service) SendQueueOverflowAlert(ctx context.Context, tenantID uuid.UUID, queueDepth int) error {
	s.logger.Warn("queue overflow", "tenant", tenantID, "depth", queueDepth)
	return nil
}

func (s *Service) sendEmail(to, subject, body string) error {
	if s.smtp.Host == "" {
		return nil // SMTP not configured
	}
	auth := smtp.PlainAuth("", s.smtp.Username, s.smtp.Password, s.smtp.Host)
	addr := fmt.Sprintf("%s:%d", s.smtp.Host, s.smtp.Port)
	msg := []byte(fmt.Sprintf("To: %s\r\nSubject: %s\r\n\r\n%s", to, subject, body))
	return smtp.SendMail(addr, auth, s.smtp.From, []string{to}, msg)
}

func (s *Service) sendWebhook(ctx context.Context, url string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook: status %d", resp.StatusCode)
	}
	return nil
}
