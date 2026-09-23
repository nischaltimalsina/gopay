-- Add hash-chaining columns to audit_log for tamper-evident logging.
-- entry_hash = SHA256(id || actor || action || entity_type || entity_id || details || created_at || previous_hash)
-- previous_hash = entry_hash of the preceding audit entry (or 'GENESIS' for the first entry)

ALTER TABLE audit_log ADD COLUMN IF NOT EXISTS entry_hash VARCHAR(64);
ALTER TABLE audit_log ADD COLUMN IF NOT EXISTS previous_hash VARCHAR(64);

CREATE INDEX IF NOT EXISTS idx_audit_log_entry_hash ON audit_log (entry_hash);
