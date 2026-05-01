package routing_test

import (
	"context"
	"testing"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/service/routing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Stub implementations ---

type stubRuleRepo struct {
	rules []*domain.RoutingRule
}

func (s *stubRuleRepo) Upsert(_ context.Context, r *domain.RoutingRule) error {
	s.rules = append(s.rules, r)
	return nil
}
func (s *stubRuleRepo) GetByID(_ context.Context, _ uuid.UUID, id uuid.UUID) (*domain.RoutingRule, error) {
	for _, r := range s.rules {
		if r.ID == id {
			return r, nil
		}
	}
	return nil, domain.ErrNotFound
}
func (s *stubRuleRepo) ListByTenant(_ context.Context, _ uuid.UUID) ([]*domain.RoutingRule, error) {
	return s.rules, nil
}
func (s *stubRuleRepo) Delete(_ context.Context, _ uuid.UUID, id uuid.UUID) error {
	for i, r := range s.rules {
		if r.ID == id {
			s.rules = append(s.rules[:i], s.rules[i+1:]...)
			return nil
		}
	}
	return domain.ErrNotFound
}

type stubRoutingCache struct{ policy *domain.RoutingPolicy }

func (s *stubRoutingCache) SetPolicy(_ context.Context, p *domain.RoutingPolicy) error {
	s.policy = p
	return nil
}
func (s *stubRoutingCache) GetPolicy(_ context.Context, _ uuid.UUID) (*domain.RoutingPolicy, error) {
	return nil, nil // always miss cache in tests
}
func (s *stubRoutingCache) Invalidate(_ context.Context, _ uuid.UUID) error { return nil }

type stubHealthCache struct{ down map[string]bool }

func (s *stubHealthCache) Set(_ context.Context, st *domain.ProviderHealthStatus) error {
	if s.down == nil {
		s.down = map[string]bool{}
	}
	s.down[string(st.ProviderID)] = !st.IsHealthy()
	return nil
}
func (s *stubHealthCache) Get(_ context.Context, _ uuid.UUID, pid domain.ProviderID) (*domain.ProviderHealthStatus, error) {
	if s.down != nil && s.down[string(pid)] {
		return &domain.ProviderHealthStatus{ProviderID: pid, Status: domain.ProviderStatusUnhealthy}, nil
	}
	return &domain.ProviderHealthStatus{ProviderID: pid, Status: domain.ProviderStatusHealthy}, nil
}
func (s *stubHealthCache) Delete(_ context.Context, _ uuid.UUID, _ domain.ProviderID) error {
	return nil
}

type stubCreditCache struct{ disabled map[string]bool }

func (s *stubCreditCache) Set(_ context.Context, _ *domain.CreditSnapshot) error { return nil }
func (s *stubCreditCache) Get(_ context.Context, _ uuid.UUID, _ domain.ProviderID) (*domain.CreditSnapshot, error) {
	return nil, nil
}
func (s *stubCreditCache) SetDisabled(_ context.Context, _ uuid.UUID, pid domain.ProviderID) error {
	if s.disabled == nil {
		s.disabled = map[string]bool{}
	}
	s.disabled[string(pid)] = true
	return nil
}
func (s *stubCreditCache) IsDisabled(_ context.Context, _ uuid.UUID, pid domain.ProviderID) (bool, error) {
	return s.disabled != nil && s.disabled[string(pid)], nil
}

// --- Tests ---

func newEngine(rules []*domain.RoutingRule, downProviders []string, disabledProviders []string) (engine *routing.EngineTestable) {
	ruleRepo := &stubRuleRepo{rules: rules}
	routeCache := &stubRoutingCache{}
	healthCache := &stubHealthCache{}
	creditCache := &stubCreditCache{}

	for _, p := range downProviders {
		_ = healthCache.Set(context.Background(), &domain.ProviderHealthStatus{
			ProviderID: domain.ProviderID(p),
			Status:     domain.ProviderStatusUnhealthy,
		})
	}
	for _, p := range disabledProviders {
		_ = creditCache.SetDisabled(context.Background(), uuid.New(), domain.ProviderID(p))
	}

	return routing.NewTestable(ruleRepo, routeCache, healthCache, creditCache)
}

func TestSelectProviders_DefaultOrder(t *testing.T) {
	tenantID := uuid.New()
	defaultRule := &domain.RoutingRule{
		ID:            uuid.New(),
		TenantID:      tenantID,
		Type:          domain.RuleTypeDefault,
		Priority:      999,
		ProviderOrder: []domain.ProviderID{domain.ProviderX, domain.ProviderY},
		Enabled:       true,
	}

	engine := newEngine([]*domain.RoutingRule{defaultRule}, nil, nil)
	msg := &domain.Message{CountryCode: "US"}

	providers, err := engine.SelectProviders(context.Background(), tenantID, msg)
	require.NoError(t, err)
	assert.Equal(t, []domain.ProviderID{domain.ProviderX, domain.ProviderY}, providers)
}

func TestSelectProviders_CountryRuleOverridesDefault(t *testing.T) {
	tenantID := uuid.New()
	rules := []*domain.RoutingRule{
		{
			ID:            uuid.New(),
			TenantID:      tenantID,
			Type:          domain.RuleTypeCountry,
			Priority:      10,
			CountryCodes:  []string{"DE"},
			ProviderOrder: []domain.ProviderID{domain.ProviderZ},
			Enabled:       true,
		},
		{
			ID:            uuid.New(),
			TenantID:      tenantID,
			Type:          domain.RuleTypeDefault,
			Priority:      999,
			ProviderOrder: []domain.ProviderID{domain.ProviderX, domain.ProviderY},
			Enabled:       true,
		},
	}

	engine := newEngine(rules, nil, nil)
	msg := &domain.Message{CountryCode: "DE"}

	providers, err := engine.SelectProviders(context.Background(), tenantID, msg)
	require.NoError(t, err)
	assert.Equal(t, []domain.ProviderID{domain.ProviderZ}, providers)
}

func TestSelectProviders_UnhealthyProviderFiltered(t *testing.T) {
	tenantID := uuid.New()
	rules := []*domain.RoutingRule{
		{
			ID:            uuid.New(),
			TenantID:      tenantID,
			Type:          domain.RuleTypeDefault,
			Priority:      999,
			ProviderOrder: []domain.ProviderID{domain.ProviderX, domain.ProviderY},
			Enabled:       true,
		},
	}

	engine := newEngine(rules, []string{"provider_x"}, nil)
	msg := &domain.Message{CountryCode: "US"}

	providers, err := engine.SelectProviders(context.Background(), tenantID, msg)
	require.NoError(t, err)
	assert.Equal(t, []domain.ProviderID{domain.ProviderY}, providers)
}

func TestSelectProviders_CreditDisabledProviderFiltered(t *testing.T) {
	tenantID := uuid.New()
	rules := []*domain.RoutingRule{
		{
			ID:            uuid.New(),
			TenantID:      tenantID,
			Type:          domain.RuleTypeDefault,
			Priority:      999,
			ProviderOrder: []domain.ProviderID{domain.ProviderX, domain.ProviderY},
			Enabled:       true,
		},
	}

	engine := newEngine(rules, nil, []string{"provider_x"})
	msg := &domain.Message{}

	providers, err := engine.SelectProviders(context.Background(), tenantID, msg)
	require.NoError(t, err)
	assert.Equal(t, []domain.ProviderID{domain.ProviderY}, providers)
}

func TestSelectProviders_NoProviderAvailable(t *testing.T) {
	tenantID := uuid.New()
	rules := []*domain.RoutingRule{
		{
			ID:            uuid.New(),
			TenantID:      tenantID,
			Type:          domain.RuleTypeDefault,
			Priority:      999,
			ProviderOrder: []domain.ProviderID{domain.ProviderX},
			Enabled:       true,
		},
	}

	engine := newEngine(rules, []string{"provider_x"}, nil)
	msg := &domain.Message{}

	providers, err := engine.SelectProviders(context.Background(), tenantID, msg)
	require.NoError(t, err)
	assert.Empty(t, providers)
}

func TestSelectProviders_NumberRangeRule(t *testing.T) {
	tenantID := uuid.New()
	rules := []*domain.RoutingRule{
		{
			ID:            uuid.New(),
			TenantID:      tenantID,
			Type:          domain.RuleTypeNumberRange,
			Priority:      5,
			NumberPrefix:  "+447",
			ProviderOrder: []domain.ProviderID{domain.ProviderW},
			Enabled:       true,
		},
		{
			ID:            uuid.New(),
			TenantID:      tenantID,
			Type:          domain.RuleTypeDefault,
			Priority:      999,
			ProviderOrder: []domain.ProviderID{domain.ProviderX},
			Enabled:       true,
		},
	}

	engine := newEngine(rules, nil, nil)
	msg := &domain.Message{To: "+447700900000"}

	providers, err := engine.SelectProviders(context.Background(), tenantID, msg)
	require.NoError(t, err)
	assert.Equal(t, []domain.ProviderID{domain.ProviderW}, providers)
}
