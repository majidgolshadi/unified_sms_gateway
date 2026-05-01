package credit

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/provider"
	"unified_sms_gateway/internal/repository"
	rediscache "unified_sms_gateway/internal/repository/redis"
	"unified_sms_gateway/internal/service"

	"github.com/google/uuid"
)

type Service struct {
	tenants     repository.TenantRepository
	credentials repository.ProviderCredentialRepository
	creditRepo  repository.CreditRepository
	creditCache *rediscache.CreditCache
	registry    *provider.Registry
	notifier    service.NotificationService
	logger      *slog.Logger
}

func New(
	tenants repository.TenantRepository,
	credentials repository.ProviderCredentialRepository,
	creditRepo repository.CreditRepository,
	creditCache *rediscache.CreditCache,
	registry *provider.Registry,
	notifier service.NotificationService,
	logger *slog.Logger,
) service.CreditMonitoringService {
	return &Service{
		tenants:     tenants,
		credentials: credentials,
		creditRepo:  creditRepo,
		creditCache: creditCache,
		registry:    registry,
		notifier:    notifier,
		logger:      logger,
	}
}

func (s *Service) PollAllCredits(ctx context.Context) error {
	tenants, err := s.tenants.ListActive(ctx)
	if err != nil {
		return fmt.Errorf("credit service: list tenants: %w", err)
	}

	for _, tenant := range tenants {
		creds, err := s.credentials.ListByTenant(ctx, tenant.ID)
		if err != nil {
			s.logger.Warn("credit poll: list credentials failed", "tenant", tenant.ID, "error", err)
			continue
		}
		for _, cred := range creds {
			if !cred.Enabled {
				continue
			}
			s.pollOne(ctx, tenant.ID, cred.ProviderID)
		}
	}
	return nil
}

func (s *Service) pollOne(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) {
	pollCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	adapter, err := s.registry.GetAdapter(pollCtx, tenantID, providerID)
	if err != nil {
		s.logger.Warn("credit poll: get adapter failed", "tenant", tenantID, "provider", providerID, "error", err)
		return
	}

	snapshot, err := adapter.GetCreditBalance(pollCtx)
	if err != nil {
		s.logger.Warn("credit poll: get balance failed", "tenant", tenantID, "provider", providerID, "error", err)
		return
	}
	snapshot.TenantID = tenantID

	// Persist snapshot
	if err = s.creditRepo.UpsertSnapshot(ctx, snapshot); err != nil {
		s.logger.Warn("credit poll: persist snapshot failed", "error", err)
	}
	// Update cache
	_ = s.creditCache.Set(ctx, snapshot)

	// Check threshold
	threshold, err := s.creditRepo.GetThreshold(ctx, tenantID, providerID)
	if err != nil {
		return // no threshold configured — that's fine
	}

	if snapshot.Balance <= threshold.CriticalAt {
		_ = s.creditCache.SetDisabled(ctx, tenantID, providerID)
		if s.notifier != nil {
			_ = s.notifier.SendCreditAlert(ctx, tenantID, providerID, snapshot, threshold)
		}
	} else if snapshot.Balance <= threshold.WarnAt {
		if s.notifier != nil {
			_ = s.notifier.SendCreditAlert(ctx, tenantID, providerID, snapshot, threshold)
		}
	}
}

func (s *Service) GetSnapshot(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.CreditSnapshot, error) {
	// Try cache
	if snap, err := s.creditCache.Get(ctx, tenantID, providerID); err == nil && snap != nil {
		return snap, nil
	}
	return s.creditRepo.GetLatestSnapshot(ctx, tenantID, providerID)
}

func (s *Service) UpsertThreshold(ctx context.Context, threshold *domain.CreditThreshold) error {
	if threshold.ID == uuid.Nil {
		threshold.ID = uuid.New()
	}
	return s.creditRepo.UpsertThreshold(ctx, threshold)
}

func (s *Service) DeleteThreshold(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) error {
	return s.creditRepo.DeleteThreshold(ctx, tenantID, providerID)
}

func (s *Service) ListSnapshots(ctx context.Context, tenantID uuid.UUID) ([]*domain.CreditSnapshot, error) {
	return s.creditRepo.ListLatestSnapshots(ctx, tenantID)
}
