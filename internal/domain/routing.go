package domain

import (
	"time"

	"github.com/google/uuid"
)

type RoutingRuleType string

const (
	RuleTypeCountry     RoutingRuleType = "country"
	RuleTypeNumberRange RoutingRuleType = "number_range"
	RuleTypeDefault     RoutingRuleType = "default"
)

type RoutingRule struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	Name          string
	Type          RoutingRuleType
	Priority      int
	CountryCodes  []string
	NumberPrefix  string
	International *bool
	ProviderOrder []ProviderID
	Enabled       bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type RoutingPolicy struct {
	TenantID     uuid.UUID
	DefaultOrder []ProviderID
	Rules        []*RoutingRule
}
