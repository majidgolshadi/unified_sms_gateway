package postgres

import (
	"context"
	"errors"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RoutingRuleRepo struct {
	db *pgxpool.Pool
}

func NewRoutingRuleRepo(db *pgxpool.Pool) repository.RoutingRuleRepository {
	return &RoutingRuleRepo{db: db}
}

func (r *RoutingRuleRepo) Upsert(ctx context.Context, rule *domain.RoutingRule) error {
	providerOrder := make([]string, len(rule.ProviderOrder))
	for i, p := range rule.ProviderOrder {
		providerOrder[i] = string(p)
	}
	_, err := r.db.Exec(ctx,
		`INSERT INTO routing_rules
		 (id, tenant_id, name, type, priority, country_codes, number_prefix, international, provider_order, enabled, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,NOW(),NOW())
		 ON CONFLICT (id) DO UPDATE
		 SET name=EXCLUDED.name, type=EXCLUDED.type, priority=EXCLUDED.priority,
		     country_codes=EXCLUDED.country_codes, number_prefix=EXCLUDED.number_prefix,
		     international=EXCLUDED.international, provider_order=EXCLUDED.provider_order,
		     enabled=EXCLUDED.enabled, updated_at=NOW()`,
		rule.ID, rule.TenantID, rule.Name, string(rule.Type), rule.Priority,
		rule.CountryCodes, rule.NumberPrefix, rule.International, providerOrder, rule.Enabled,
	)
	return err
}

func (r *RoutingRuleRepo) GetByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.RoutingRule, error) {
	row := r.db.QueryRow(ctx,
		`SELECT id, tenant_id, name, type, priority, country_codes, number_prefix, international,
		        provider_order, enabled, created_at, updated_at
		 FROM routing_rules WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return scanRoutingRule(row)
}

func (r *RoutingRuleRepo) ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.RoutingRule, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, tenant_id, name, type, priority, country_codes, number_prefix, international,
		        provider_order, enabled, created_at, updated_at
		 FROM routing_rules WHERE tenant_id=$1 AND enabled=true ORDER BY priority ASC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []*domain.RoutingRule
	for rows.Next() {
		rule, err := scanRoutingRule(rows)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

func (r *RoutingRuleRepo) Delete(ctx context.Context, tenantID uuid.UUID, ruleID uuid.UUID) error {
	tag, err := r.db.Exec(ctx,
		`DELETE FROM routing_rules WHERE id=$1 AND tenant_id=$2`, ruleID, tenantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func scanRoutingRule(row pgx.Row) (*domain.RoutingRule, error) {
	var rule domain.RoutingRule
	var ruleType string
	var providerOrder []string
	err := row.Scan(
		&rule.ID, &rule.TenantID, &rule.Name, &ruleType, &rule.Priority,
		&rule.CountryCodes, &rule.NumberPrefix, &rule.International,
		&providerOrder, &rule.Enabled, &rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	rule.Type = domain.RoutingRuleType(ruleType)
	rule.ProviderOrder = make([]domain.ProviderID, len(providerOrder))
	for i, p := range providerOrder {
		rule.ProviderOrder[i] = domain.ProviderID(p)
	}
	return &rule, nil
}
