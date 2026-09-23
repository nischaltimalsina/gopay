-- 005_terminals.up.sql

CREATE TABLE IF NOT EXISTS terminals (
    id                      BIGSERIAL PRIMARY KEY,
    merchant_id             BIGINT NOT NULL REFERENCES merchants(id),
    device_id               TEXT NOT NULL UNIQUE,
    attestation_cert        TEXT,
    attestation_expires_at  TIMESTAMPTZ,
    last_attestation_check  TIMESTAMPTZ,
    status                  TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'revoked')),
    registered_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_sync_at            TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_terminals_merchant ON terminals (merchant_id);
CREATE INDEX IF NOT EXISTS idx_terminals_device ON terminals (device_id);
CREATE INDEX IF NOT EXISTS idx_terminals_status ON terminals (status);
