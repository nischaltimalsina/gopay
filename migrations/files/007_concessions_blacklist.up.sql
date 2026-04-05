-- 007_concessions_blacklist.up.sql

CREATE TABLE IF NOT EXISTS concession_rules (
    id                BIGSERIAL PRIMARY KEY,
    card_type_id      BIGINT NOT NULL REFERENCES card_types(id),
    merchant_category TEXT NOT NULL,
    discount_type     TEXT NOT NULL CHECK (discount_type IN ('percentage', 'fixed')),
    discount_value    BIGINT NOT NULL CHECK (discount_value >= 0),
    active            BOOLEAN NOT NULL DEFAULT true,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_concession_rules_lookup ON concession_rules (card_type_id, merchant_category, active);

CREATE TABLE IF NOT EXISTS blacklist (
    card_uid       TEXT NOT NULL PRIMARY KEY,
    reason         TEXT NOT NULL,
    blacklisted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    blacklisted_by TEXT NOT NULL
);
