// Package tenant owns identity and access management for tenants and API keys.
// ValidateAPIKey is the hot path — every authenticated request calls it.
package tenant

import (
	"context"
	"fmt"
	"time"
	"unified_sms_gateway/internal/crypto"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/repository"
	"unified_sms_gateway/internal/service"

	"github.com/google/uuid"
)

type Service struct {
	tenants repository.TenantRepository
	apiKeys repository.APIKeyRepository
}

func New(tenants repository.TenantRepository, apiKeys repository.APIKeyRepository) service.TenantService {
	return &Service{tenants: tenants, apiKeys: apiKeys}
}

func (s *Service) Register(ctx context.Context, req service.RegisterTenantRequest) (*domain.Tenant, string, error) {
	if req.Slug == "" {
		return nil, "", fmt.Errorf("%w: slug is required", domain.ErrInvalidInput)
	}
	if req.Name == "" {
		return nil, "", fmt.Errorf("%w: name is required", domain.ErrInvalidInput)
	}

	now := time.Now()
	tenant := &domain.Tenant{
		ID:        uuid.New(),
		Name:      req.Name,
		Slug:      req.Slug,
		Status:    domain.TenantStatusActive,
		Plan:      req.Plan,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.tenants.Create(ctx, tenant); err != nil {
		return nil, "", fmt.Errorf("tenant service register: %w", err)
	}

	// Issue a full-scoped default key at registration so the tenant is immediately usable
	// without a separate key-issue step.
	rawKey, err := s.issueKey(ctx, tenant.ID, "default", []string{"sms:send", "sms:status", "admin"}, nil)
	if err != nil {
		return nil, "", err
	}

	return tenant, rawKey, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*domain.Tenant, error) {
	return s.tenants.GetByID(ctx, id)
}

func (s *Service) Suspend(ctx context.Context, id uuid.UUID) error {
	tenant, err := s.tenants.GetByID(ctx, id)
	if err != nil {
		return err
	}
	tenant.Status = domain.TenantStatusSuspended
	return s.tenants.Update(ctx, tenant)
}

func (s *Service) IssueAPIKey(ctx context.Context, tenantID uuid.UUID, label string, scopes []string, expiresAt *time.Time) (string, error) {
	return s.issueKey(ctx, tenantID, label, scopes, expiresAt)
}

func (s *Service) RevokeAPIKey(ctx context.Context, keyID uuid.UUID) error {
	return s.apiKeys.Revoke(ctx, keyID)
}

// ValidateAPIKey uses a two-step lookup: prefix → candidate list (indexed column),
// then constant-time hash comparison. SHA-256 is used instead of bcrypt because
// this is called on every request and the prefix already narrows the candidate set.
func (s *Service) ValidateAPIKey(ctx context.Context, rawKey string) (*domain.Tenant, *domain.APIKey, error) {
	prefix := crypto.ExtractPrefix(rawKey)
	if prefix == "" {
		return nil, nil, domain.ErrUnauthorized
	}

	candidates, err := s.apiKeys.GetByPrefix(ctx, prefix)
	if err != nil {
		return nil, nil, err
	}

	wantHash := crypto.HashAPIKey(rawKey)
	for _, k := range candidates {
		if !crypto.ConstantTimeEqual(k.KeyHash, wantHash) {
			continue
		}
		if !k.IsActive() {
			return nil, nil, domain.ErrUnauthorized
		}
		tenant, err := s.tenants.GetByID(ctx, k.TenantID)
		if err != nil {
			return nil, nil, err
		}
		if tenant.Status != domain.TenantStatusActive {
			return nil, nil, domain.ErrForbidden
		}
		// UpdateLastUsed is audit-only; blocking the auth path for it would add latency
		// with no functional benefit.
		go func() {
			_ = s.apiKeys.UpdateLastUsed(context.Background(), k.ID)
		}()
		return tenant, k, nil
	}
	return nil, nil, domain.ErrUnauthorized
}

func (s *Service) issueKey(ctx context.Context, tenantID uuid.UUID, label string, scopes []string, expiresAt *time.Time) (string, error) {
	rawKey, prefix, hash, err := crypto.GenerateAPIKey()
	if err != nil {
		return "", fmt.Errorf("tenant service issue key: %w", err)
	}

	k := &domain.APIKey{
		ID:        uuid.New(),
		TenantID:  tenantID,
		KeyHash:   hash,
		KeyPrefix: prefix,
		Label:     label,
		Scopes:    scopes,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}

	if err = s.apiKeys.Create(ctx, k); err != nil {
		return "", fmt.Errorf("tenant service create key: %w", err)
	}

	return rawKey, nil
}
