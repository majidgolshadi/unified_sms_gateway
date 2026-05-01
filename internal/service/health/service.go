package health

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
	registry    *provider.Registry
	cache       *rediscache.HealthCache
	logger      *slog.Logger
}

func New(
	tenants repository.TenantRepository,
	credentials repository.ProviderCredentialRepository,
	registry *provider.Registry,
	cache *rediscache.HealthCache,
	logger *slog.Logger,
) service.ProviderHealthService {
	return &Service{
		tenants:     tenants,
		credentials: credentials,
		registry:    registry,
		cache:       cache,
		logger:      logger,
	}
}

func (s *Service) RunChecks(ctx context.Context) error {
	tenants, err := s.tenants.ListActive(ctx)
	if err != nil {
		return fmt.Errorf("health service: list tenants: %w", err)
	}

	for _, tenant := range tenants {
		creds, err := s.credentials.ListByTenant(ctx, tenant.ID)
		if err != nil {
			s.logger.Warn("health check: list credentials failed", "tenant", tenant.ID, "error", err)
			continue
		}
		for _, cred := range creds {
			if !cred.Enabled {
				continue
			}
			s.checkOne(ctx, tenant.ID, cred.ProviderID)
		}
	}
	return nil
}

func (s *Service) checkOne(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) {
	checkCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	adapter, err := s.registry.GetAdapter(checkCtx, tenantID, providerID)
	if err != nil {
		s.logger.Warn("health check: get adapter failed", "tenant", tenantID, "provider", providerID, "error", err)
		return
	}

	latency, err := adapter.CheckHealth(checkCtx)
	status := &domain.ProviderHealthStatus{
		ProviderID:  providerID,
		TenantID:    tenantID,
		Latency:     latency,
		LastChecked: time.Now(),
	}

	if err != nil {
		status.Status = domain.ProviderStatusUnhealthy
		status.Incident = &domain.ProviderIncident{
			StartedAt:   time.Now(),
			Description: err.Error(),
		}
		s.logger.Warn("provider unhealthy", "tenant", tenantID, "provider", providerID, "error", err)
	} else {
		status.Status = domain.ProviderStatusHealthy
	}

	if cacheErr := s.cache.Set(ctx, status); cacheErr != nil {
		s.logger.Warn("health check: cache write failed", "error", cacheErr)
	}
}

func (s *Service) GetStatus(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.ProviderHealthStatus, error) {
	status, err := s.cache.Get(ctx, tenantID, providerID)
	if err != nil {
		return nil, err
	}
	if status == nil {
		return &domain.ProviderHealthStatus{
			ProviderID: providerID,
			TenantID:   tenantID,
			Status:     domain.ProviderStatusHealthy, // assume healthy if not yet checked
		}, nil
	}
	return status, nil
}

func (s *Service) GetAllStatuses(ctx context.Context, tenantID uuid.UUID) ([]*domain.ProviderHealthStatus, error) {
	creds, err := s.credentials.ListByTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	var statuses []*domain.ProviderHealthStatus
	for _, cred := range creds {
		st, err := s.GetStatus(ctx, tenantID, cred.ProviderID)
		if err != nil {
			continue
		}
		statuses = append(statuses, st)
	}
	return statuses, nil
}

func (s *Service) MarkProviderDown(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID, reason string) error {
	status := &domain.ProviderHealthStatus{
		ProviderID:  providerID,
		TenantID:    tenantID,
		Status:      domain.ProviderStatusUnhealthy,
		LastChecked: time.Now(),
		Incident: &domain.ProviderIncident{
			StartedAt:   time.Now(),
			Description: reason,
		},
	}
	return s.cache.Set(ctx, status)
}
