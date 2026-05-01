// Package credential is the only layer that touches plaintext provider config.
// Encrypt on write, decrypt on read; all other layers see either ciphertext
// (in the DB) or plain domain.ProviderConfig (in memory, never logged).
package credential

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"unified_sms_gateway/internal/crypto"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/repository"
	"unified_sms_gateway/internal/service"

	"github.com/google/uuid"
)

type Service struct {
	repo   repository.ProviderCredentialRepository
	crypto *crypto.Service
}

func New(repo repository.ProviderCredentialRepository, cryptoSvc *crypto.Service) service.ProviderCredentialService {
	return &Service{repo: repo, crypto: cryptoSvc}
}

func (s *Service) Upsert(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID, cfg *domain.ProviderConfig) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("credential service: marshal: %w", err)
	}
	encrypted, err := s.crypto.Encrypt(data)
	if err != nil {
		return fmt.Errorf("credential service: encrypt: %w", err)
	}

	cred := &domain.ProviderCredential{
		ID:              uuid.New(),
		TenantID:        tenantID,
		ProviderID:      providerID,
		EncryptedConfig: encrypted,
		Enabled:         true,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	return s.repo.Upsert(ctx, cred)
}

func (s *Service) Get(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.ProviderConfig, error) {
	cred, err := s.repo.GetByTenantAndProvider(ctx, tenantID, providerID)
	if err != nil {
		return nil, err
	}
	// Check Enabled before decrypting — avoids crypto work for a disabled credential.
	if !cred.Enabled {
		return nil, fmt.Errorf("%w: provider %s is disabled", domain.ErrForbidden, providerID)
	}

	plain, err := s.crypto.Decrypt(cred.EncryptedConfig)
	if err != nil {
		return nil, fmt.Errorf("credential service: decrypt: %w", err)
	}

	var cfg domain.ProviderConfig
	if err = json.Unmarshal(plain, &cfg); err != nil {
		return nil, fmt.Errorf("credential service: unmarshal: %w", err)
	}
	return &cfg, nil
}

func (s *Service) Delete(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) error {
	return s.repo.Delete(ctx, tenantID, providerID)
}

func (s *Service) List(ctx context.Context, tenantID uuid.UUID) ([]*domain.ProviderCredential, error) {
	creds, err := s.repo.ListByTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	// Zero out before returning — List is a metadata endpoint; ciphertext should
	// never leave this package, even if the caller is internal.
	for _, c := range creds {
		c.EncryptedConfig = nil
	}
	return creds, nil
}
