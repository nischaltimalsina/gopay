-- 011_card_provisioning_log.up.sql

CREATE TABLE IF NOT EXISTS card_provisioning_log (
    id              BIGSERIAL PRIMARY KEY,
    card_uid        TEXT NOT NULL,
    card_type       TEXT NOT NULL,
    batch_id        TEXT NOT NULL,
    provisioned_by  TEXT NOT NULL,
    provisioned_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    hsm_session_id  TEXT,
    station_id      TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_provisioning_log_card ON card_provisioning_log (card_uid);
CREATE INDEX IF NOT EXISTS idx_provisioning_log_batch ON card_provisioning_log (batch_id);
