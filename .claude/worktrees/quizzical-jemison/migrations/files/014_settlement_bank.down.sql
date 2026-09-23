DROP INDEX IF EXISTS idx_settlements_bank_file_id;
DROP INDEX IF EXISTS idx_settlement_files_created_at;
DROP INDEX IF EXISTS idx_settlement_files_status;

ALTER TABLE settlements DROP CONSTRAINT IF EXISTS fk_settlements_bank_file;

ALTER TABLE settlements DROP COLUMN IF EXISTS failure_reason;
ALTER TABLE settlements DROP COLUMN IF EXISTS bank_confirmed_at;
ALTER TABLE settlements DROP COLUMN IF EXISTS bank_file_id;
ALTER TABLE settlements DROP COLUMN IF EXISTS bank_reference;

DROP TABLE IF EXISTS settlement_files;
