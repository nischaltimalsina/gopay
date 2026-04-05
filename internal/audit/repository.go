package audit

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

const genesisHash = "GENESIS"

// computeEntryHash computes SHA-256(id || actor || action || entity_type || entity_id || details || created_at || previous_hash).
func computeEntryHash(e *Entry) string {
	detailsJSON, _ := json.Marshal(e.Details)
	input := fmt.Sprintf("%d|%s|%s|%s|%s|%s|%s|%s",
		e.ID, e.Actor, e.Action, e.EntityType, e.EntityID,
		string(detailsJSON), e.CreatedAt.UTC().Format("2006-01-02T15:04:05.000000Z07:00"), e.PreviousHash)
	h := sha256.Sum256([]byte(input))
	return hex.EncodeToString(h[:])
}

// Record inserts a new audit log entry with hash-chain integrity.
// Each entry's hash links to the previous entry, forming a tamper-evident chain.
func (r *Repository) Record(ctx context.Context, entry *Entry) error {
	detailsJSON, err := json.Marshal(entry.Details)
	if err != nil {
		return fmt.Errorf("marshaling audit details: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning audit transaction: %w", err)
	}
	defer tx.Rollback()

	// Get the last entry's hash for chain linking
	var previousHash string
	err = tx.QueryRowContext(ctx,
		`SELECT COALESCE(entry_hash, '') FROM audit_log ORDER BY id DESC LIMIT 1 FOR UPDATE`).
		Scan(&previousHash)
	if err == sql.ErrNoRows || previousHash == "" {
		previousHash = genesisHash
	} else if err != nil {
		return fmt.Errorf("querying previous hash: %w", err)
	}

	// Insert the entry
	err = tx.QueryRowContext(ctx,
		`INSERT INTO audit_log (actor, action, entity_type, entity_id, details, previous_hash)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, created_at`,
		entry.Actor, entry.Action, entry.EntityType, entry.EntityID, detailsJSON, previousHash,
	).Scan(&entry.ID, &entry.CreatedAt)
	if err != nil {
		return fmt.Errorf("inserting audit entry: %w", err)
	}

	// Compute and set entry hash (requires ID and created_at from INSERT)
	entry.PreviousHash = previousHash
	entry.EntryHash = computeEntryHash(entry)

	_, err = tx.ExecContext(ctx,
		`UPDATE audit_log SET entry_hash = $1 WHERE id = $2`,
		entry.EntryHash, entry.ID)
	if err != nil {
		return fmt.Errorf("setting entry hash: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing audit entry: %w", err)
	}

	return nil
}

// VerifyChain checks the integrity of the audit log hash chain.
// It reads entries in order and verifies each entry's hash matches the expected computation.
func (r *Repository) VerifyChain(ctx context.Context, limit int) (*ChainVerifyResult, error) {
	if limit <= 0 {
		limit = 1000
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, actor, action, entity_type, entity_id, details, entry_hash, previous_hash, created_at
		 FROM audit_log
		 WHERE entry_hash IS NOT NULL
		 ORDER BY id ASC LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("querying audit chain: %w", err)
	}
	defer rows.Close()

	result := &ChainVerifyResult{Valid: true}
	var prevHash string
	var count int

	for rows.Next() {
		var e Entry
		var detailsJSON []byte
		var entryHash, previousHash sql.NullString

		if err := rows.Scan(&e.ID, &e.Actor, &e.Action, &e.EntityType, &e.EntityID,
			&detailsJSON, &entryHash, &previousHash, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning audit entry: %w", err)
		}

		if detailsJSON != nil {
			if err := json.Unmarshal(detailsJSON, &e.Details); err != nil {
				return nil, fmt.Errorf("unmarshaling audit details: %w", err)
			}
		}

		e.EntryHash = entryHash.String
		e.PreviousHash = previousHash.String

		if count == 0 {
			result.FirstID = e.ID
		}
		result.LastID = e.ID
		count++

		// Verify chain link: previous_hash must match the prior entry's entry_hash
		if count > 1 && e.PreviousHash != prevHash {
			result.Valid = false
			result.BrokenAtID = &e.ID
			result.Error = fmt.Sprintf("chain broken: entry %d previous_hash mismatch", e.ID)
			break
		}

		// Verify entry hash is correct
		expectedHash := computeEntryHash(&e)
		if e.EntryHash != expectedHash {
			result.Valid = false
			result.BrokenAtID = &e.ID
			result.Error = fmt.Sprintf("chain broken: entry %d hash mismatch", e.ID)
			break
		}

		prevHash = e.EntryHash
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating audit chain: %w", err)
	}

	result.EntriesChecked = count
	return result, nil
}

// List queries audit log entries with optional filters.
func (r *Repository) List(ctx context.Context, filter ListFilter) ([]Entry, error) {
	query := `SELECT id, actor, action, entity_type, entity_id, details, COALESCE(entry_hash, ''), COALESCE(previous_hash, ''), created_at FROM audit_log`
	var conditions []string
	var args []any
	idx := 1

	if filter.EntityType != "" {
		conditions = append(conditions, fmt.Sprintf("entity_type = $%d", idx))
		args = append(args, filter.EntityType)
		idx++
	}
	if filter.EntityID != "" {
		conditions = append(conditions, fmt.Sprintf("entity_id = $%d", idx))
		args = append(args, filter.EntityID)
		idx++
	}
	if filter.Actor != "" {
		conditions = append(conditions, fmt.Sprintf("actor = $%d", idx))
		args = append(args, filter.Actor)
		idx++
	}
	if filter.Action != "" {
		conditions = append(conditions, fmt.Sprintf("action = $%d", idx))
		args = append(args, filter.Action)
		idx++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY created_at DESC"

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	query += fmt.Sprintf(" LIMIT $%d", idx)
	args = append(args, limit)
	idx++

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", idx)
		args = append(args, filter.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying audit log: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var e Entry
		var detailsJSON []byte
		if err := rows.Scan(&e.ID, &e.Actor, &e.Action, &e.EntityType, &e.EntityID, &detailsJSON, &e.EntryHash, &e.PreviousHash, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning audit entry: %w", err)
		}
		if detailsJSON != nil {
			if err := json.Unmarshal(detailsJSON, &e.Details); err != nil {
				return nil, fmt.Errorf("unmarshaling audit details: %w", err)
			}
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// GetByEntityID returns all audit entries for a specific entity.
func (r *Repository) GetByEntityID(ctx context.Context, entityType, entityID string) ([]Entry, error) {
	return r.List(ctx, ListFilter{
		EntityType: entityType,
		EntityID:   entityID,
		Limit:      200,
	})
}
