CREATE TABLE routing_rules (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name           TEXT NOT NULL,
    type           TEXT NOT NULL CHECK (type IN ('country', 'number_range', 'default')),
    priority       INT NOT NULL DEFAULT 100,
    country_codes  TEXT[] NOT NULL DEFAULT '{}',
    number_prefix  TEXT NOT NULL DEFAULT '',
    international  BOOLEAN,
    provider_order TEXT[] NOT NULL,
    enabled        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_routing_rules_tenant ON routing_rules(tenant_id, priority);
