-- Extend settlements table for bank integration
-- Adds bank reference tracking, file generation, and confirmation tracking

ALTER TABLE settlements ADD COLUMN IF NOT EXISTS bank_reference VARCHAR(255);
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS bank_file_id   BIGINT;
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS bank_confirmed_at TIMESTAMPTZ;
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS failure_reason TEXT;

-- Settlement files track generated bank settlement files (CSV/SFTP)
CREATE TABLE IF NOT EXISTS settlement_files (
    id              BIGSERIAL PRIMARY KEY,
    filename        VARCHAR(500) NOT NULL,
    file_format     VARCHAR(20)  NOT NULL DEFAULT 'csv',  -- csv, iso20022
    total_records   INT          NOT NULL DEFAULT 0,
    total_amount    BIGINT       NOT NULL DEFAULT 0,       -- paisa
    total_fees      BIGINT       NOT NULL DEFAULT 0,       -- paisa
    total_net       BIGINT       NOT NULL DEFAULT 0,       -- paisa
    status          VARCHAR(20)  NOT NULL DEFAULT 'generated',  -- generated, sent, confirmed, failed
    sent_at         TIMESTAMPTZ,
    confirmed_at    TIMESTAMPTZ,
    error_message   TEXT,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Link settlements to their bank file
ALTER TABLE settlements ADD CONSTRAINT fk_settlements_bank_file
    FOREIGN KEY (bank_file_id) REFERENCES settlement_files(id);

CREATE INDEX idx_settlement_files_status ON settlement_files(status);
CREATE INDEX idx_settlement_files_created_at ON settlement_files(created_at DESC);
CREATE INDEX idx_settlements_bank_file_id ON settlements(bank_file_id) WHERE bank_file_id IS NOT NULL;
