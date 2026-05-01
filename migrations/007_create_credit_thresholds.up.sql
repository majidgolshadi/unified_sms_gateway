CREATE TABLE credit_thresholds (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    provider_id   TEXT NOT NULL,
    warn_at       NUMERIC(20,6) NOT NULL,
    critical_at   NUMERIC(20,6) NOT NULL,
    notify_email  TEXT NOT NULL DEFAULT '',
    notify_url    TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, provider_id)
);

CREATE TABLE credit_snapshots (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    provider_id TEXT NOT NULL,
    balance     NUMERIC(20,6) NOT NULL,
    currency    TEXT NOT NULL DEFAULT '',
    snapshot_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_credit_snapshots_tenant_provider
    ON credit_snapshots(tenant_id, provider_id, snapshot_at DESC);
