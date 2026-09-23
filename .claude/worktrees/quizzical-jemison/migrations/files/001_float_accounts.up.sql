-- 001_float_accounts.up.sql
-- Tier 0: Float ledger — foundation of all money accounting

CREATE TABLE IF NOT EXISTS float_accounts (
    id          BIGSERIAL PRIMARY KEY,
    entity_type TEXT NOT NULL CHECK (entity_type IN ('agent', 'merchant', 'system_reserve', 'escrow', 'clearing')),
    entity_id   BIGINT,
    balance     BIGINT NOT NULL DEFAULT 0,
    last_reconciled_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (entity_type, entity_id)
);

CREATE INDEX IF NOT EXISTS idx_float_accounts_entity ON float_accounts (entity_type, entity_id);

CREATE TABLE IF NOT EXISTS float_ledger_entries (
    id                BIGSERIAL PRIMARY KEY,
    debit_account_id  BIGINT NOT NULL REFERENCES float_accounts(id),
    credit_account_id BIGINT NOT NULL REFERENCES float_accounts(id),
    amount            BIGINT NOT NULL CHECK (amount > 0),
    txn_reference     TEXT,
    entry_type        TEXT NOT NULL CHECK (entry_type IN ('topup', 'purchase', 'settlement', 'refund', 'adjustment', 'clearing')),
    idempotency_key   TEXT UNIQUE NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_float_ledger_entries_created ON float_ledger_entries (created_at);
CREATE INDEX IF NOT EXISTS idx_float_ledger_entries_debit ON float_ledger_entries (debit_account_id);
CREATE INDEX IF NOT EXISTS idx_float_ledger_entries_credit ON float_ledger_entries (credit_account_id);

-- Seed system accounts
INSERT INTO float_accounts (entity_type, entity_id, balance)
VALUES
    ('system_reserve', 0, 0),
    ('escrow', 0, 0),
    ('clearing', 0, 0)
ON CONFLICT (entity_type, entity_id) DO NOTHING;
