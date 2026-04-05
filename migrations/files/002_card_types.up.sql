-- 002_card_types.up.sql
-- Card type definitions with hardware-enforced limits

CREATE TABLE IF NOT EXISTS card_types (
    id                BIGSERIAL PRIMARY KEY,
    name              TEXT NOT NULL UNIQUE,
    label             TEXT NOT NULL,
    color             TEXT NOT NULL DEFAULT '#000000',
    max_balance       BIGINT NOT NULL,
    max_debit_per_txn BIGINT NOT NULL,
    offline_spend_limit BIGINT NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed card types (amounts in paisa)
INSERT INTO card_types (name, label, color, max_balance, max_debit_per_txn, offline_spend_limit)
VALUES
    ('general',  'General',        '#1E40AF', 2500000, 500000, 1500000),
    ('student',  'Student',        '#059669', 1000000, 200000,  500000),
    ('senior',   'Senior Citizen', '#D97706', 1500000, 300000,  750000)
ON CONFLICT (name) DO NOTHING;
