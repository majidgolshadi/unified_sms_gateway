package delivery

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/provider"
	"unified_sms_gateway/internal/repository"
	"unified_sms_gateway/internal/service"

	"github.com/google/uuid"
)

type Service struct {
	messages repository.MessageRepository
	events   repository.DeliveryEventRepository
	registry *provider.Registry
	logger   *slog.Logger
}

func New(
	messages repository.MessageRepository,
	events repository.DeliveryEventRepository,
	registry *provider.Registry,
	logger *slog.Logger,
) service.DeliveryTrackingService {
	return &Service{
		messages: messages,
		events:   events,
		registry: registry,
		logger:   logger,
	}
}

func (s *Service) PollPendingMessages(ctx context.Context) error {
	msgs, err := s.messages.ListPendingPoll(ctx, 2*time.Minute, 100)
	if err != nil {
		return fmt.Errorf("delivery: list pending: %w", err)
	}

	for _, msg := range msgs {
		s.pollOne(ctx, msg)
	}
	return nil
}

func (s *Service) pollOne(ctx context.Context, msg *domain.Message) {
	if msg.ProviderMsgID == "" || string(msg.ProviderID) == "" {
		return
	}

	pollCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	adapter, err := s.registry.GetAdapter(pollCtx, msg.TenantID, msg.ProviderID)
	if err != nil {
		s.logger.Warn("delivery poll: get adapter failed", "message_id", msg.ID, "error", err)
		return
	}

	status, err := adapter.GetDeliveryStatus(pollCtx, msg.ProviderMsgID)
	if err != nil {
		s.logger.Warn("delivery poll: get status failed", "message_id", msg.ID, "error", err)
		return
	}

	if status.Status == msg.Status {
		return // no change
	}

	if err = s.messages.UpdateStatus(ctx, msg.ID, status.Status, msg.ProviderMsgID); err != nil {
		s.logger.Warn("delivery poll: update status failed", "message_id", msg.ID, "error", err)
		return
	}

	event := &domain.DeliveryEvent{
		ID:         uuid.New(),
		MessageID:  msg.ID,
		TenantID:   msg.TenantID,
		EventType:  "status_update",
		ProviderID: msg.ProviderID,
		OccurredAt: time.Now(),
		CreatedAt:  time.Now(),
	}
	_ = s.events.Create(ctx, event)
}

func (s *Service) HandleWebhook(ctx context.Context, providerID domain.ProviderID, rawBody []byte, headers map[string][]string) error {
	// Webhook parsing is provider-specific. Record raw payload for later processing.
	// A production implementation would parse providerMsgID from rawBody and update message status.
	s.logger.Info("webhook received", "provider", providerID, "body_len", len(rawBody))
	return nil
}

func (s *Service) GetStatus(ctx context.Context, tenantID uuid.UUID, messageID uuid.UUID) (*domain.DeliveryStatus, error) {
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

func (s *Service) GetEvents(ctx context.Context, tenantID uuid.UUID, messageID uuid.UUID) ([]*domain.DeliveryEvent, error) {
	// Verify tenant owns the message
	if _, err := s.messages.GetByID(ctx, tenantID, messageID); err != nil {
		return nil, err
	}
	return s.events.ListByMessage(ctx, messageID)
}
