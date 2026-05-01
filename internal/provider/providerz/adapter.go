package providerz

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unified_sms_gateway/internal/domain"

	"github.com/google/uuid"
)

// Adapter implements provider.Adapter for provider_z.
// Replace placeholder HTTP calls with the actual provider API.
type Adapter struct {
	cfg    domain.ProviderConfig
	client *http.Client
	logger *slog.Logger
}

func New(cfg domain.ProviderConfig, client *http.Client, logger *slog.Logger) *Adapter {
	return &Adapter{cfg: cfg, client: client, logger: logger.With("provider", "provider_z")}
}

func (a *Adapter) ProviderID() domain.ProviderID { return domain.ProviderZ }

func (a *Adapter) CheckHealth(ctx context.Context) (time.Duration, error) {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.endpoint("/health"), nil)
	if err != nil {
		return 0, err
	}
	a.setAuth(req)
	resp, err := a.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("providerz: health check: %w", err)
	}
	defer resp.Body.Close()
	latency := time.Since(start)
	if resp.StatusCode >= 400 {
		return latency, fmt.Errorf("providerz: health check: status %d", resp.StatusCode)
	}
	return latency, nil
}

func (a *Adapter) SendSingle(ctx context.Context, msg *domain.Message) (string, error) {
	payload, _ := json.Marshal(map[string]string{"to": msg.To, "from": msg.From, "body": msg.Body})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.endpoint("/messages"), strings.NewReader(string(payload)))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	a.setAuth(req)
	resp, err := a.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("providerz: send single: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("providerz: send single: status %d: %s", resp.StatusCode, body)
	}
	var result struct {
		MessageID string `json:"message_id"`
	}
	if err = json.Unmarshal(body, &result); err != nil {
		return "", err
	}
	return result.MessageID, nil
}

func (a *Adapter) SendBatch(ctx context.Context, msgs []*domain.Message) (map[uuid.UUID]string, error) {
	results := make(map[uuid.UUID]string, len(msgs))
	for _, msg := range msgs {
		id, err := a.SendSingle(ctx, msg)
		if err != nil {
			a.logger.Warn("batch send failed", "message_id", msg.ID, "error", err)
			continue
		}
		results[msg.ID] = id
	}
	return results, nil
}

func (a *Adapter) GetDeliveryStatus(ctx context.Context, providerMsgID string) (*domain.DeliveryStatus, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.endpoint("/messages/"+providerMsgID), nil)
	if err != nil {
		return nil, err
	}
	a.setAuth(req)
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("providerz: delivery status: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return nil, domain.ErrNotFound
	}
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("providerz: delivery status: %d", resp.StatusCode)
	}
	var result struct {
		Status string `json:"status"`
	}
	if err = json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &domain.DeliveryStatus{
		ProviderID:    domain.ProviderZ,
		ProviderMsgID: providerMsgID,
		Status:        mapStatus(result.Status),
		RawStatus:     result.Status,
		UpdatedAt:     time.Now(),
	}, nil
}

func (a *Adapter) GetCreditBalance(ctx context.Context) (*domain.CreditSnapshot, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.endpoint("/account/balance"), nil)
	if err != nil {
		return nil, err
	}
	a.setAuth(req)
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("providerz: credit balance: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("providerz: credit balance: %d", resp.StatusCode)
	}
	var result struct {
		Balance  float64 `json:"balance"`
		Currency string  `json:"currency"`
	}
	if err = json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &domain.CreditSnapshot{
		ID:         uuid.New(),
		ProviderID: domain.ProviderZ,
		Balance:    result.Balance,
		Currency:   result.Currency,
		SnapshotAt: time.Now(),
	}, nil
}

func (a *Adapter) endpoint(path string) string {
	base := a.cfg.Endpoint
	if base == "" {
		base = "https://api.provider_z.example.com"
	}
	return base + path
}

func (a *Adapter) setAuth(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+a.cfg.APIKey)
}

func mapStatus(raw string) domain.MessageStatus {
	switch strings.ToLower(raw) {
	case "delivered":
		return domain.MessageStatusDelivered
	case "sent", "dispatched", "submitted":
		return domain.MessageStatusDispatched
	case "failed", "rejected", "undelivered":
		return domain.MessageStatusFailed
	default:
		return domain.MessageStatusDispatched
	}
}
