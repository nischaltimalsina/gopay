-- 012_blacklist_versioning.up.sql
-- Add sequential ID to blacklist for version tracking.
-- POS uses MAX(id) as blacklist_version to detect changes.

ALTER TABLE blacklist ADD COLUMN id BIGSERIAL;

-- Index for efficient version queries
CREATE INDEX IF NOT EXISTS idx_blacklist_id ON blacklist (id);

-- Optional: track removals for delta sync (Phase 2)
ALTER TABLE blacklist ADD COLUMN removed_at TIMESTAMPTZ;
