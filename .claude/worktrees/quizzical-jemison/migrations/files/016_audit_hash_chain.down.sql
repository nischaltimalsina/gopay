DROP INDEX IF EXISTS idx_audit_log_entry_hash;
ALTER TABLE audit_log DROP COLUMN IF EXISTS previous_hash;
ALTER TABLE audit_log DROP COLUMN IF EXISTS entry_hash;
