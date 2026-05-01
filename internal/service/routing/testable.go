// testable.go defines narrow cache interfaces and a test constructor so the
// Engine can be unit-tested without Redis. The Engine struct fields use these
// interfaces directly; the production New() wraps concrete Redis types in
// private adapters; NewTestable() accepts any in-memory implementation.
package routing

import (
	"context"
	"log/slog"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/repository"

	"github.com/google/uuid"
)

// HealthCacheReader is the subset of redis.HealthCache used by the engine.
type HealthCacheReader interface {
	Set(ctx context.Context, status *domain.ProviderHealthStatus) error
	Get(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.ProviderHealthStatus, error)
	Delete(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) error
}

// CreditCacheReader is the subset of redis.CreditCache used by the engine.
type CreditCacheReader interface {
	Set(ctx context.Context, snapshot *domain.CreditSnapshot) error
	Get(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.CreditSnapshot, error)
	SetDisabled(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) error
	IsDisabled(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (bool, error)
}

// RoutingCacheReadWriter is the subset of redis.RoutingCache used by the engine.
type RoutingCacheReadWriter interface {
	SetPolicy(ctx context.Context, policy *domain.RoutingPolicy) error
	GetPolicy(ctx context.Context, tenantID uuid.UUID) (*domain.RoutingPolicy, error)
	Invalidate(ctx context.Context, tenantID uuid.UUID) error
}

// EngineTestable exposes the Engine via interfaces for test injection.
type EngineTestable = Engine

// NewTestable creates an Engine using injected interface implementations.
// This constructor is used by tests to avoid Redis/DB dependencies.
func NewTestable(
	rules repository.RoutingRuleRepository,
	routeCache RoutingCacheReadWriter,
	healthCache HealthCacheReader,
	creditCache CreditCacheReader,
) *Engine {
	return &Engine{
		rules:       rules,
		routeCache:  routeCache,
		healthCache: healthCache,
		creditCache: creditCache,
		logger:      slog.Default(),
	}
}
