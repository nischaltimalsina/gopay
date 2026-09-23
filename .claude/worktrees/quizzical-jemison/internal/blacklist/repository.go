package blacklist

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Add inserts a card into the blacklist. If the card is already blacklisted, returns an error.
func (r *Repository) Add(ctx context.Context, cardUID, reason, actionBy string) (*Entry, error) {
	var e Entry
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO blacklist (card_uid, reason, blacklisted_by)
		 VALUES ($1, $2, $3)
		 RETURNING id, card_uid, reason, blacklisted_at, blacklisted_by, removed_at`,
		cardUID, reason, actionBy).
		Scan(&e.ID, &e.CardUID, &e.Reason, &e.BlacklistedAt, &e.BlacklistedBy, &e.RemovedAt)
	if err != nil {
		return nil, fmt.Errorf("adding card %s to blacklist: %w", cardUID, err)
	}
	return &e, nil
}

// Remove marks a blacklisted card as removed (soft delete).
func (r *Repository) Remove(ctx context.Context, cardUID string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE blacklist SET removed_at = $1 WHERE card_uid = $2 AND removed_at IS NULL`,
		time.Now().UTC(), cardUID)
	if err != nil {
		return fmt.Errorf("removing card %s from blacklist: %w", cardUID, err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return fmt.Errorf("card %s not found in active blacklist", cardUID)
	}
	return nil
}

// GetByCardUID returns the blacklist entry for a card, or nil if not blacklisted.
func (r *Repository) GetByCardUID(ctx context.Context, cardUID string) (*Entry, error) {
	var e Entry
	err := r.db.QueryRowContext(ctx,
		`SELECT id, card_uid, reason, blacklisted_at, blacklisted_by, removed_at
		 FROM blacklist WHERE card_uid = $1 AND removed_at IS NULL`, cardUID).
		Scan(&e.ID, &e.CardUID, &e.Reason, &e.BlacklistedAt, &e.BlacklistedBy, &e.RemovedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("getting blacklist entry for %s: %w", cardUID, err)
	}
	return &e, nil
}

// ListActive returns all currently blacklisted cards (not removed).
func (r *Repository) ListActive(ctx context.Context) ([]Entry, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, card_uid, reason, blacklisted_at, blacklisted_by, removed_at
		 FROM blacklist WHERE removed_at IS NULL ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("listing blacklist: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.CardUID, &e.Reason, &e.BlacklistedAt, &e.BlacklistedBy, &e.RemovedAt); err != nil {
			return nil, fmt.Errorf("scanning blacklist entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// GetVersion returns the current blacklist version (max id) and count of active entries.
func (r *Repository) GetVersion(ctx context.Context) (*VersionResponse, error) {
	var v VersionResponse
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(id), 0), COUNT(*), COALESCE(MAX(blacklisted_at), NOW())
		 FROM blacklist WHERE removed_at IS NULL`).
		Scan(&v.Version, &v.Count, &v.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting blacklist version: %w", err)
	}
	return &v, nil
}

// IsBlacklisted checks if a card UID is on the active blacklist.
func (r *Repository) IsBlacklisted(ctx context.Context, cardUID string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM blacklist WHERE card_uid = $1 AND removed_at IS NULL`, cardUID).
		Scan(&count)
	if err != nil {
		return false, fmt.Errorf("checking blacklist for %s: %w", cardUID, err)
	}
	return count > 0, nil
}
