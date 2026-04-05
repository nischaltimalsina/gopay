-- 003_cards.up.sql

CREATE TABLE IF NOT EXISTS cards (
    id               BIGSERIAL PRIMARY KEY,
    uid              TEXT NOT NULL UNIQUE,
    card_type_id     BIGINT NOT NULL REFERENCES card_types(id),
    status           TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'expired', 'blacklisted')),
    balance_snapshot BIGINT NOT NULL DEFAULT 0,
    issued_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at       TIMESTAMPTZ,
    region           TEXT,
    agent_id         BIGINT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_cards_uid ON cards (uid);
CREATE INDEX IF NOT EXISTS idx_cards_status ON cards (status);
