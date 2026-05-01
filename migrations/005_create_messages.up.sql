CREATE TABLE messages (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL REFERENCES tenants(id),
    idempotency_key  TEXT,
    to_number        TEXT NOT NULL,
    from_number      TEXT NOT NULL DEFAULT '',
    body             TEXT,
    body_scrubbed    BOOLEAN NOT NULL DEFAULT FALSE,
    country_code     TEXT NOT NULL DEFAULT '',
    is_international BOOLEAN NOT NULL DEFAULT FALSE,
    provider_id      TEXT,
    provider_msg_id  TEXT,
    status           TEXT NOT NULL DEFAULT 'pending'
                         CHECK (status IN ('pending','queued','dispatched','delivered','failed','expired')),
    attempt_count    INT NOT NULL DEFAULT 0,
    scheduled_at     TIMESTAMPTZ,
    sent_at          TIMESTAMPTZ,
    delivered_at     TIMESTAMPTZ,
    failure_reason   TEXT,
    metadata         JSONB NOT NULL DEFAULT '{}',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Prevent duplicate sends for same tenant + idempotency key
CREATE UNIQUE INDEX idx_messages_idempotency
    ON messages(tenant_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL;

CREATE INDEX idx_messages_tenant_status ON messages(tenant_id, status, created_at DESC);
CREATE INDEX idx_messages_provider_msg  ON messages(provider_id, provider_msg_id)
    WHERE provider_msg_id IS NOT NULL;

-- Delivery tracker polls only dispatched messages
CREATE INDEX idx_messages_pending_poll  ON messages(status, updated_at)
    WHERE status = 'dispatched';
