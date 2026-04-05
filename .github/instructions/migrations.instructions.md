---
description: "Use when writing PostgreSQL migration files. Covers migration ordering, reversibility, and safety patterns for the payment system."
applyTo: "migrations/**"
---

# Migration Guidelines

- Every migration MUST have both `up` and `down` — test rollback before merging
- Ordering: float tables (Tier 0) → entities → transactions → compliance → jobs
- Use `IF NOT EXISTS` / `IF EXISTS` for idempotent migrations
- New columns: add as nullable → backfill → add NOT NULL (never in one step)
- Never drop a column in the same release as the code removal
- Money columns: `BIGINT NOT NULL DEFAULT 0` — never DECIMAL/NUMERIC/FLOAT
- Always add `created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()` to new tables
- Index naming: `idx_{table}_{columns}` (e.g., `idx_transactions_card_counter`)
