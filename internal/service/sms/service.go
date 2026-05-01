// Package sms owns the primary SMS send path including inline provider failover.
// It does not own delivery status polling — that belongs to DeliveryTrackingService
// to keep the write and reconciliation concerns separate.
package sms

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/provider"
	"unified_sms_gateway/internal/repository"
	"unified_sms_gateway/internal/service"

	"github.com/google/uuid"
)

type Service struct {
	messages  repository.MessageRepository
	events    repository.DeliveryEventRepository
	routing   service.RoutingEngine
	registry  *provider.Registry
	logger    *slog.Logger
}

func New(
	messages repository.MessageRepository,
	events repository.DeliveryEventRepository,
	routing service.RoutingEngine,
	registry *provider.Registry,
	logger *slog.Logger,
) service.SMSOrchestrationService {
	return &Service{
		messages: messages,
		events:   events,
		routing:  routing,
		registry: registry,
		logger:   logger,
	}
}

func (s *Service) SendSingle(ctx context.Context, req service.SendSingleRequest) (*domain.Message, error) {
	if req.To == "" {
		return nil, fmt.Errorf("%w: 'to' is required", domain.ErrInvalidInput)
	}
	if req.Body == "" {
		return nil, fmt.Errorf("%w: 'body' is required", domain.ErrInvalidInput)
	}

	now := time.Now()
	msg := &domain.Message{
		ID:             uuid.New(),
		TenantID:       req.TenantID,
		IdempotencyKey: req.IdempotencyKey,
		To:             req.To,
		From:           req.From,
		Body:           req.Body,
		CountryCode:    extractCountryCode(req.To),
		IsInternational: isInternational(req.To),
		Status:         domain.MessageStatusPending,
		Metadata:       req.Metadata,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// Persist before dispatch so the record exists even if all providers fail,
	// enabling idempotency checks and audit on retry or support lookup.
	if err := s.messages.Create(ctx, msg); err != nil {
		return nil, fmt.Errorf("sms service: create message: %w", err)
	}

	providers, err := s.routing.SelectProviders(ctx, req.TenantID, msg)
	if err != nil {
		return nil, fmt.Errorf("sms service: select providers: %w", err)
	}

	if len(providers) == 0 {
		_ = s.messages.UpdateStatus(ctx, msg.ID, domain.MessageStatusFailed, "")
		_ = s.messages.UpdateAttemptCount(ctx, msg.ID, 0, "no provider available")
		return nil, domain.ErrNoProviderAvailable
	}

	// Inline failover: try each provider in order
	for _, pid := range providers {
		providerMsgID, err := s.dispatch(ctx, msg, pid)
		if err != nil {
			s.logger.Warn("provider dispatch failed, trying next",
				"provider", pid, "message_id", msg.ID, "error", err)
			_ = s.messages.UpdateAttemptCount(ctx, msg.ID, msg.AttemptCount+1, err.Error())
			msg.AttemptCount++
			continue
		}

		msg.ProviderID = pid
		msg.ProviderMsgID = providerMsgID
		msg.Status = domain.MessageStatusDispatched
		_ = s.messages.UpdateStatus(ctx, msg.ID, domain.MessageStatusDispatched, providerMsgID)

		// Record dispatch event
		_ = s.recordEvent(ctx, msg, "dispatched", nil)
		return msg, nil
	}

	_ = s.messages.UpdateStatus(ctx, msg.ID, domain.MessageStatusFailed, "")
	return nil, fmt.Errorf("%w: all providers failed", domain.ErrProviderError)
}

// dispatch enforces a 30s per-provider timeout so a slow provider cannot block
// the entire failover chain beyond the HTTP server's write timeout.
func (s *Service) dispatch(ctx context.Context, msg *domain.Message, pid domain.ProviderID) (string, error) {
	dispatchCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	adapter, err := s.registry.GetAdapter(dispatchCtx, msg.TenantID, pid)
	if err != nil {
		return "", fmt.Errorf("get adapter: %w", err)
	}

	providerMsgID, err := adapter.SendSingle(dispatchCtx, msg)
	if err != nil {
		return "", fmt.Errorf("send single: %w", err)
	}
	return providerMsgID, nil
}

// SendBatch delegates to SendSingle per message so each message gets the full
// failover logic independently. Partial success is intentional — a batch result
// with FailureCount > 0 still returns a batch (not an error) so callers can retry
// only the failed subset.
func (s *Service) SendBatch(ctx context.Context, req service.SendBatchRequest) (*domain.MessageBatch, error) {
	batch := &domain.MessageBatch{
		ID:             uuid.New(),
		TenantID:       req.TenantID,
		IdempotencyKey: req.IdempotencyKey,
		Status:         domain.BatchStatusProcessing,
		TotalCount:     len(req.Messages),
		CreatedAt:      time.Now(),
	}

	for _, msgReq := range req.Messages {
		msgReq.TenantID = req.TenantID
		if msgReq.From == "" {
			msgReq.From = req.From
		}
		msg, err := s.SendSingle(ctx, msgReq)
		if err != nil {
			batch.FailureCount++
			s.logger.Warn("batch: single send failed", "to", msgReq.To, "error", err)
			continue
		}
		batch.SuccessCount++
		batch.Messages = append(batch.Messages, msg)
	}

	if batch.FailureCount == 0 {
		batch.Status = domain.BatchStatusComplete
	} else if batch.SuccessCount > 0 {
		batch.Status = domain.BatchStatusPartial
	} else {
		batch.Status = domain.BatchStatusProcessing // all failed, keep as processing for retry
	}

	return batch, nil
}

func (s *Service) GetMessageStatus(ctx context.Context, tenantID uuid.UUID, messageID uuid.UUID) (*domain.DeliveryStatus, error) {
	msg, err := s.messages.GetByID(ctx, tenantID, messageID)
	if err != nil {
		return nil, err
	}

	return &domain.DeliveryStatus{
		MessageID:     msg.ID,
		TenantID:      msg.TenantID,
		ProviderID:    msg.ProviderID,
		ProviderMsgID: msg.ProviderMsgID,
		Status:        msg.Status,
		UpdatedAt:     msg.UpdatedAt,
	}, nil
}

func (s *Service) recordEvent(ctx context.Context, msg *domain.Message, eventType string, payload []byte) error {
	event := &domain.DeliveryEvent{
		ID:         uuid.New(),
		MessageID:  msg.ID,
		TenantID:   msg.TenantID,
		EventType:  eventType,
		ProviderID: msg.ProviderID,
		RawPayload: payload,
		OccurredAt: time.Now(),
		CreatedAt:  time.Now(),
	}
	return s.events.Create(ctx, event)
}

// extractCountryCode parses the country code from an E.164 number.
// Returns ISO 3166-1 alpha-2 code as a best-effort lookup (simplified).
func extractCountryCode(phone string) string {
	phone = strings.TrimPrefix(phone, "+")
	// This is a simplified mapping — Phase 3 replaces this with nyaruka/phonenumbers
	if strings.HasPrefix(phone, "1") {
		return "US"
	}
	if strings.HasPrefix(phone, "44") {
		return "GB"
	}
	if strings.HasPrefix(phone, "49") {
		return "DE"
	}
	if strings.HasPrefix(phone, "90") {
		return "TR"
	}
	return ""
}

func isInternational(phone string) bool {
	// Simplified: non-US numbers treated as international
	phone = strings.TrimPrefix(phone, "+")
	return !strings.HasPrefix(phone, "1")
}
