package routing

import (
	"context"
	"log/slog"
	"strings"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/repository"
	rediscache "unified_sms_gateway/internal/repository/redis"
	"unified_sms_gateway/internal/service"

	"github.com/google/uuid"
)

// Engine selects providers for a message based on routing rules, health, and credit status.
type Engine struct {
	rules       repository.RoutingRuleRepository
	routeCache  RoutingCacheReadWriter
	healthCache HealthCacheReader
	creditCache CreditCacheReader
	logger      *slog.Logger
}

func New(
	rules repository.RoutingRuleRepository,
	routeCache *rediscache.RoutingCache,
	healthCache *rediscache.HealthCache,
	creditCache *rediscache.CreditCache,
	logger *slog.Logger,
) service.RoutingEngine {
	return &Engine{
		rules:       rules,
		routeCache:  &routingCacheAdapter{routeCache},
		healthCache: &healthCacheAdapter{healthCache},
		creditCache: &creditCacheAdapter{creditCache},
		logger:      logger,
	}
}

func (e *Engine) SelectProviders(ctx context.Context, tenantID uuid.UUID, msg *domain.Message) ([]domain.ProviderID, error) {
	policy, err := e.GetPolicy(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	var candidates []domain.ProviderID
	for _, rule := range policy.Rules {
		if !rule.Enabled {
			continue
		}
		if e.ruleMatches(rule, msg) {
			candidates = rule.ProviderOrder
			break
		}
	}

	if len(candidates) == 0 {
		candidates = policy.DefaultOrder
	}

	return e.filterAvailable(ctx, tenantID, candidates), nil
}

func (e *Engine) GetPolicy(ctx context.Context, tenantID uuid.UUID) (*domain.RoutingPolicy, error) {
	if policy, err := e.routeCache.GetPolicy(ctx, tenantID); err == nil && policy != nil {
		return policy, nil
	}

	rules, err := e.rules.ListByTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	var defaultOrder []domain.ProviderID
	var matchRules []*domain.RoutingRule
	for _, r := range rules {
		if r.Type == domain.RuleTypeDefault {
			defaultOrder = r.ProviderOrder
		} else {
			matchRules = append(matchRules, r)
		}
	}

	policy := &domain.RoutingPolicy{
		TenantID:     tenantID,
		DefaultOrder: defaultOrder,
		Rules:        matchRules,
	}
	_ = e.routeCache.SetPolicy(ctx, policy)
	return policy, nil
}

func (e *Engine) UpsertRule(ctx context.Context, rule *domain.RoutingRule) error {
	if err := e.rules.Upsert(ctx, rule); err != nil {
		return err
	}
	return e.routeCache.Invalidate(ctx, rule.TenantID)
}

func (e *Engine) DeleteRule(ctx context.Context, tenantID uuid.UUID, ruleID uuid.UUID) error {
	if err := e.rules.Delete(ctx, tenantID, ruleID); err != nil {
		return err
	}
	return e.routeCache.Invalidate(ctx, tenantID)
}

func (e *Engine) ruleMatches(rule *domain.RoutingRule, msg *domain.Message) bool {
	switch rule.Type {
	case domain.RuleTypeCountry:
		for _, cc := range rule.CountryCodes {
			if strings.EqualFold(cc, msg.CountryCode) {
				return true
			}
		}
		return false
	case domain.RuleTypeNumberRange:
		if rule.NumberPrefix == "" {
			return false
		}
		num := strings.TrimPrefix(msg.To, "+")
		return strings.HasPrefix(num, strings.TrimPrefix(rule.NumberPrefix, "+"))
	default:
		return false
	}
}

func (e *Engine) filterAvailable(ctx context.Context, tenantID uuid.UUID, providers []domain.ProviderID) []domain.ProviderID {
	var available []domain.ProviderID
	for _, pid := range providers {
		if !e.isAvailable(ctx, tenantID, pid) {
			e.logger.Debug("provider filtered out", "provider", pid, "tenant", tenantID)
			continue
		}
		available = append(available, pid)
	}
	return available
}

func (e *Engine) isAvailable(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) bool {
	status, err := e.healthCache.Get(ctx, tenantID, providerID)
	if err == nil && status != nil && !status.IsHealthy() {
		return false
	}
	disabled, err := e.creditCache.IsDisabled(ctx, tenantID, providerID)
	if err == nil && disabled {
		return false
	}
	return true
}

// --- Adapters wrapping concrete Redis cache types to the Engine interfaces ---

type routingCacheAdapter struct{ inner *rediscache.RoutingCache }

func (a *routingCacheAdapter) SetPolicy(ctx context.Context, p *domain.RoutingPolicy) error {
	return a.inner.SetPolicy(ctx, p)
}
func (a *routingCacheAdapter) GetPolicy(ctx context.Context, id uuid.UUID) (*domain.RoutingPolicy, error) {
	return a.inner.GetPolicy(ctx, id)
}
func (a *routingCacheAdapter) Invalidate(ctx context.Context, id uuid.UUID) error {
	return a.inner.Invalidate(ctx, id)
}

type healthCacheAdapter struct{ inner *rediscache.HealthCache }

func (a *healthCacheAdapter) Set(ctx context.Context, s *domain.ProviderHealthStatus) error {
	return a.inner.Set(ctx, s)
}
func (a *healthCacheAdapter) Get(ctx context.Context, tid uuid.UUID, pid domain.ProviderID) (*domain.ProviderHealthStatus, error) {
	return a.inner.Get(ctx, tid, pid)
}
func (a *healthCacheAdapter) Delete(ctx context.Context, tid uuid.UUID, pid domain.ProviderID) error {
	return a.inner.Delete(ctx, tid, pid)
}

type creditCacheAdapter struct{ inner *rediscache.CreditCache }

func (a *creditCacheAdapter) Set(ctx context.Context, s *domain.CreditSnapshot) error {
	return a.inner.Set(ctx, s)
}
func (a *creditCacheAdapter) Get(ctx context.Context, tid uuid.UUID, pid domain.ProviderID) (*domain.CreditSnapshot, error) {
	return a.inner.Get(ctx, tid, pid)
}
func (a *creditCacheAdapter) SetDisabled(ctx context.Context, tid uuid.UUID, pid domain.ProviderID) error {
	return a.inner.SetDisabled(ctx, tid, pid)
}
func (a *creditCacheAdapter) IsDisabled(ctx context.Context, tid uuid.UUID, pid domain.ProviderID) (bool, error) {
	return a.inner.IsDisabled(ctx, tid, pid)
}
