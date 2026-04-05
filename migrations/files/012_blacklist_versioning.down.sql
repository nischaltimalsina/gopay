-- 012_blacklist_versioning.down.sql

ALTER TABLE blacklist DROP COLUMN IF EXISTS removed_at;
DROP INDEX IF EXISTS idx_blacklist_id;
ALTER TABLE blacklist DROP COLUMN IF EXISTS id;
