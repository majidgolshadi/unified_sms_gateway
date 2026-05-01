// Package service defines the canonical contracts between every application
// layer. Keeping all interfaces here (rather than co-located with
// implementations) means new implementations can be added without circular
// imports, and the full service graph is visible in one file.
package service

import (
	"context"
	"time"
	"unified_sms_gateway/internal/domain"

	"github.com/google/uuid"
)

// --- Tenant & Auth ---

type RegisterTenantRequest struct {
	Name string
	Slug string
	Plan string
}

// TenantService owns identity and access. ValidateAPIKey is the hot path —
// every authenticated request calls it, so it must be fast (Redis → DB).
// It returns both Tenant and APIKey because downstream middleware may need
// scopes (on the key) and plan/status (on the tenant) independently.
type TenantService interface {
	Register(ctx context.Context, req RegisterTenantRequest) (*domain.Tenant, string, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Tenant, error)
	Suspend(ctx context.Context, id uuid.UUID) error
	// IssueAPIKey allows one tenant to hold multiple keys with different scopes
	// (e.g., read-only key for reporting, admin key for provisioning).
	IssueAPIKey(ctx context.Context, tenantID uuid.UUID, label string, scopes []string, expiresAt *time.Time) (string, error)
	RevokeAPIKey(ctx context.Context, keyID uuid.UUID) error
	ValidateAPIKey(ctx context.Context, rawKey string) (*domain.Tenant, *domain.APIKey, error)
}

// --- SMS Orchestration ---

type SendSingleRequest struct {
	TenantID       uuid.UUID
	To             string
	From           string
	Body           string
	IdempotencyKey string
	Metadata       map[string]string
}

type SendBatchRequest struct {
	TenantID       uuid.UUID
	Messages       []SendSingleRequest
	From           string // default sender; individual messages may override
	IdempotencyKey string
}

// SMSOrchestrationService is the primary send path. It owns provider selection,
// inline failover, and message persistence. It does NOT own delivery status
// polling — that belongs to DeliveryTrackingService to keep concerns separate.
type SMSOrchestrationService interface {
	SendSingle(ctx context.Context, req SendSingleRequest) (*domain.Message, error)
	SendBatch(ctx context.Context, req SendBatchRequest) (*domain.MessageBatch, error)
	// GetMessageStatus is a thin read; real-time status comes from DeliveryTrackingService.
	GetMessageStatus(ctx context.Context, tenantID uuid.UUID, messageID uuid.UUID) (*domain.DeliveryStatus, error)
}

// --- Routing Engine ---

// RoutingEngine translates message attributes into an ordered provider list.
// The returned slice is in failover order — callers try index 0 first, then 1, etc.
// An empty slice means no provider is available; callers decide whether to queue or drop.
type RoutingEngine interface {
	SelectProviders(ctx context.Context, tenantID uuid.UUID, msg *domain.Message) ([]domain.ProviderID, error)
	GetPolicy(ctx context.Context, tenantID uuid.UUID) (*domain.RoutingPolicy, error)
	// UpsertRule invalidates the routing cache for the tenant so the next
	// SelectProviders call re-reads fresh rules from the database.
	UpsertRule(ctx context.Context, rule *domain.RoutingRule) error
	DeleteRule(ctx context.Context, tenantID uuid.UUID, ruleID uuid.UUID) error
}

// --- Delivery Tracking ---

// DeliveryTrackingService reconciles message state with providers.
// It has two entry points: periodic polling (called by the worker) and
// real-time webhooks (called by the handler). Both ultimately update
// the same messages table and emit delivery events.
type DeliveryTrackingService interface {
	PollPendingMessages(ctx context.Context) error
	HandleWebhook(ctx context.Context, providerID domain.ProviderID, rawBody []byte, headers map[string][]string) error
	GetStatus(ctx context.Context, tenantID uuid.UUID, messageID uuid.UUID) (*domain.DeliveryStatus, error)
	GetEvents(ctx context.Context, tenantID uuid.UUID, messageID uuid.UUID) ([]*domain.DeliveryEvent, error)
}

// --- Credit Monitoring ---

// CreditMonitoringService watches provider balances and enforces thresholds.
// When a provider's balance falls below CriticalAt it is flagged in Redis so
// the RoutingEngine excludes it without a DB round-trip on every send.
type CreditMonitoringService interface {
	PollAllCredits(ctx context.Context) error
	GetSnapshot(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.CreditSnapshot, error)
	UpsertThreshold(ctx context.Context, threshold *domain.CreditThreshold) error
	DeleteThreshold(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) error
	ListSnapshots(ctx context.Context, tenantID uuid.UUID) ([]*domain.CreditSnapshot, error)
}

// --- Provider Health ---

// ProviderHealthService writes health status to Redis (TTL 2m) so the
// RoutingEngine can read it without hitting the DB on every request.
// MarkProviderDown can be called manually (e.g., from an admin endpoint)
// in addition to the automatic detection in RunChecks.
type ProviderHealthService interface {
	RunChecks(ctx context.Context) error
	GetStatus(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.ProviderHealthStatus, error)
	GetAllStatuses(ctx context.Context, tenantID uuid.UUID) ([]*domain.ProviderHealthStatus, error)
	MarkProviderDown(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID, reason string) error
}

// --- Notification ---

// NotificationService is intentionally fire-and-forget from the caller's
// perspective. Failures are logged but do not surface as errors to the sender.
type NotificationService interface {
	SendCreditAlert(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID, snapshot *domain.CreditSnapshot, threshold *domain.CreditThreshold) error
	SendProviderIncidentAlert(ctx context.Context, tenantID uuid.UUID, incident *domain.ProviderIncident) error
	SendAllProvidersDownAlert(ctx context.Context, tenantID uuid.UUID) error
	SendQueueOverflowAlert(ctx context.Context, tenantID uuid.UUID, queueDepth int) error
}

// --- Queue ---

// QueueService backs the Phase 4 retry path. It is only invoked when
// SelectProviders returns an empty list (all providers unavailable), not for
// individual provider dispatch failures — those fail over inline.
// The interface is separate so Phase 1–3 can inject a no-op implementation.
type QueueService interface {
	EnqueueForRetry(ctx context.Context, msg *domain.Message, delay time.Duration) error
	EnqueueBatch(ctx context.Context, msgs []*domain.Message) error
	MoveToDLQ(ctx context.Context, msg *domain.Message, reason string) error
	ConsumeRetry(ctx context.Context, handler func(context.Context, *domain.Message) error) error
}

// --- Provider Credential ---

// ProviderCredentialService is the only layer that touches plaintext config.
// It decrypts on read and encrypts on write; callers always work with
// domain.ProviderConfig (plain) or domain.ProviderCredential (metadata only).
type ProviderCredentialService interface {
	Upsert(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID, config *domain.ProviderConfig) error
	Get(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.ProviderConfig, error)
	Delete(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) error
	// List returns metadata only — EncryptedConfig is zeroed before returning.
	List(ctx context.Context, tenantID uuid.UUID) ([]*domain.ProviderCredential, error)
}
