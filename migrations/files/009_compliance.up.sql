-- 009_compliance.up.sql

CREATE TABLE IF NOT EXISTS compliance_snapshots (
    id                 BIGSERIAL PRIMARY KEY,
    snapshot_date      DATE NOT NULL,
    total_card_balance BIGINT NOT NULL,
    system_reserve     BIGINT NOT NULL,
    escrow_balance     BIGINT NOT NULL,
    clearing_balance   BIGINT NOT NULL,
    difference         BIGINT NOT NULL,
    status             TEXT NOT NULL DEFAULT 'ok' CHECK (status IN ('ok', 'alert', 'critical')),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_compliance_snapshots_date ON compliance_snapshots (snapshot_date);

CREATE TABLE IF NOT EXISTS nrb_reports (
    id            BIGSERIAL PRIMARY KEY,
    report_type   TEXT NOT NULL,
    period_start  TIMESTAMPTZ NOT NULL,
    period_end    TIMESTAMPTZ NOT NULL,
    generated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    submitted_at  TIMESTAMPTZ,
    data_json     JSONB NOT NULL DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS audit_log (
    id          BIGSERIAL PRIMARY KEY,
    actor       TEXT NOT NULL,
    action      TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id   TEXT NOT NULL,
    details     JSONB,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_log_entity ON audit_log (entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_created ON audit_log (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_log_actor ON audit_log (actor);
