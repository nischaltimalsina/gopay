-- 006_transactions.up.sql

CREATE TABLE IF NOT EXISTS transactions (
    id           BIGSERIAL PRIMARY KEY,
    card_uid     TEXT NOT NULL,
    terminal_id  BIGINT NOT NULL REFERENCES terminals(id),
    amount       BIGINT NOT NULL CHECK (amount > 0),
    type         TEXT NOT NULL CHECK (type IN ('debit', 'credit', 'refund')),
    mac          TEXT NOT NULL,
    sequence_no  BIGINT NOT NULL DEFAULT 0,
    card_counter BIGINT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'pending_sync' CHECK (status IN ('pending_sync', 'synced', 'disputed')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    synced_at    TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_card_counter ON transactions (card_uid, card_counter);
CREATE INDEX IF NOT EXISTS idx_transactions_terminal_status ON transactions (terminal_id, status);
CREATE INDEX IF NOT EXISTS idx_transactions_created_status ON transactions (created_at, status);
