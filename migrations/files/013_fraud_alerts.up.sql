-- Fraud detection alerts table
-- Stores detected anomalies: counter gaps, sync anomalies, velocity violations, MAC mismatches

CREATE TABLE IF NOT EXISTS fraud_alerts (
    id              BIGSERIAL PRIMARY KEY,
    alert_type      VARCHAR(50)  NOT NULL,  -- counter_gap, sync_anomaly, velocity, mac_mismatch
    severity        VARCHAR(20)  NOT NULL DEFAULT 'medium',  -- low, medium, high, critical
    card_uid        VARCHAR(64),
    terminal_id     BIGINT       REFERENCES terminals(id),
    merchant_id     BIGINT       REFERENCES merchants(id),
    details         JSONB        NOT NULL DEFAULT '{}',
    status          VARCHAR(20)  NOT NULL DEFAULT 'open',  -- open, investigating, resolved, false_positive
    resolved_by     VARCHAR(255),
    resolved_at     TIMESTAMPTZ,
    resolution_note TEXT,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Indexes for common query patterns
CREATE INDEX idx_fraud_alerts_status ON fraud_alerts(status);
CREATE INDEX idx_fraud_alerts_type ON fraud_alerts(alert_type);
CREATE INDEX idx_fraud_alerts_severity ON fraud_alerts(severity);
CREATE INDEX idx_fraud_alerts_card_uid ON fraud_alerts(card_uid) WHERE card_uid IS NOT NULL;
CREATE INDEX idx_fraud_alerts_terminal_id ON fraud_alerts(terminal_id) WHERE terminal_id IS NOT NULL;
CREATE INDEX idx_fraud_alerts_merchant_id ON fraud_alerts(merchant_id) WHERE merchant_id IS NOT NULL;
CREATE INDEX idx_fraud_alerts_created_at ON fraud_alerts(created_at DESC);
CREATE INDEX idx_fraud_alerts_open ON fraud_alerts(status, severity) WHERE status = 'open';
