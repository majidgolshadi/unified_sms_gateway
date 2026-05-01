package repository

import (
	"context"
	"time"
	"unified_sms_gateway/internal/domain"

	"github.com/google/uuid"
)

type TenantRepository interface {
	Create(ctx context.Context, t *domain.Tenant) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Tenant, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Tenant, error)
	Update(ctx context.Context, t *domain.Tenant) error
	ListActive(ctx context.Context) ([]*domain.Tenant, error)
}

type APIKeyRepository interface {
	Create(ctx context.Context, k *domain.APIKey) error
	GetByPrefix(ctx context.Context, prefix string) ([]*domain.APIKey, error)
	Revoke(ctx context.Context, keyID uuid.UUID) error
	ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.APIKey, error)
	UpdateLastUsed(ctx context.Context, keyID uuid.UUID) error
}

type MessageRepository interface {
	Create(ctx context.Context, m *domain.Message) error
	GetByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.Message, error)
	GetByIdempotencyKey(ctx context.Context, tenantID uuid.UUID, key string) (*domain.Message, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.MessageStatus, providerMsgID string) error
	UpdateAttemptCount(ctx context.Context, id uuid.UUID, count int, failureReason string) error
	ListPendingPoll(ctx context.Context, olderThan time.Duration, limit int) ([]*domain.Message, error)
}

type ProviderCredentialRepository interface {
	Upsert(ctx context.Context, cred *domain.ProviderCredential) error
	GetByTenantAndProvider(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.ProviderCredential, error)
	ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.ProviderCredential, error)
	Delete(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) error
}

type RoutingRuleRepository interface {
	Upsert(ctx context.Context, r *domain.RoutingRule) error
	GetByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.RoutingRule, error)
	ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.RoutingRule, error)
	Delete(ctx context.Context, tenantID uuid.UUID, ruleID uuid.UUID) error
}

type DeliveryEventRepository interface {
	Create(ctx context.Context, e *domain.DeliveryEvent) error
	ListByMessage(ctx context.Context, messageID uuid.UUID) ([]*domain.DeliveryEvent, error)
}

type CreditRepository interface {
	UpsertSnapshot(ctx context.Context, s *domain.CreditSnapshot) error
	GetLatestSnapshot(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.CreditSnapshot, error)
	ListLatestSnapshots(ctx context.Context, tenantID uuid.UUID) ([]*domain.CreditSnapshot, error)
	UpsertThreshold(ctx context.Context, t *domain.CreditThreshold) error
	GetThreshold(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.CreditThreshold, error)
	DeleteThreshold(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) error
	ListThresholds(ctx context.Context, tenantID uuid.UUID) ([]*domain.CreditThreshold, error)
}

type AuditEntry struct {
	TenantID   *uuid.UUID
	ActorID    *uuid.UUID
	Action     string
	Resource   string
	ResourceID string
	Metadata   map[string]any
	IPAddress  string
}

type AuditRepository interface {
	Log(ctx context.Context, entry *AuditEntry) error
}
