-- 008_settlements.up.sql

CREATE TABLE IF NOT EXISTS merchant_receivables (
    merchant_id          BIGINT NOT NULL PRIMARY KEY REFERENCES merchants(id),
    total_synced_amount  BIGINT NOT NULL DEFAULT 0,
    total_settled_amount BIGINT NOT NULL DEFAULT 0,
    pending_sync_estimate BIGINT NOT NULL DEFAULT 0,
    last_updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS settlements (
    id            BIGSERIAL PRIMARY KEY,
    merchant_id   BIGINT NOT NULL REFERENCES merchants(id),
    period_start  TIMESTAMPTZ NOT NULL,
    period_end    TIMESTAMPTZ NOT NULL,
    total_amount  BIGINT NOT NULL CHECK (total_amount >= 0),
    fee_amount    BIGINT NOT NULL DEFAULT 0 CHECK (fee_amount >= 0),
    net_amount    BIGINT NOT NULL CHECK (net_amount >= 0),
    status        TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'paid', 'failed')),
    settled_at    TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_settlements_merchant ON settlements (merchant_id);
CREATE INDEX IF NOT EXISTS idx_settlements_status ON settlements (status);
CREATE INDEX IF NOT EXISTS idx_settlements_period ON settlements (period_start, period_end);
