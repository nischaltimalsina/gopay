package compliance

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

// CreateSnapshot inserts a compliance snapshot record.
func (r *Repository) CreateSnapshot(ctx context.Context, s *Snapshot) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO compliance_snapshots (snapshot_date, total_card_balance, system_reserve, escrow_balance, clearing_balance, difference, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		s.SnapshotDate, s.TotalCardBalance, s.SystemReserve, s.EscrowBalance,
		s.ClearingBalance, s.Difference, s.Status).
		Scan(&s.ID, &s.CreatedAt)
	if err != nil {
		return fmt.Errorf("creating compliance snapshot: %w", err)
	}
	return nil
}

// GetLatest returns the most recent compliance snapshot.
func (r *Repository) GetLatest(ctx context.Context) (*Snapshot, error) {
	var s Snapshot
	err := r.db.QueryRowContext(ctx,
		`SELECT id, snapshot_date, total_card_balance, system_reserve, escrow_balance, clearing_balance, difference, status, created_at
		 FROM compliance_snapshots ORDER BY created_at DESC LIMIT 1`).
		Scan(&s.ID, &s.SnapshotDate, &s.TotalCardBalance, &s.SystemReserve,
			&s.EscrowBalance, &s.ClearingBalance, &s.Difference, &s.Status, &s.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("getting latest compliance snapshot: %w", err)
	}
	return &s, nil
}

// ListByDateRange returns snapshots within a date range.
func (r *Repository) ListByDateRange(ctx context.Context, from, to time.Time) ([]Snapshot, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, snapshot_date, total_card_balance, system_reserve, escrow_balance, clearing_balance, difference, status, created_at
		 FROM compliance_snapshots
		 WHERE snapshot_date >= $1 AND snapshot_date <= $2
		 ORDER BY snapshot_date DESC`, from, to)
	if err != nil {
		return nil, fmt.Errorf("listing compliance snapshots: %w", err)
	}
	defer rows.Close()

	var snapshots []Snapshot
	for rows.Next() {
		var s Snapshot
		if err := rows.Scan(&s.ID, &s.SnapshotDate, &s.TotalCardBalance, &s.SystemReserve,
			&s.EscrowBalance, &s.ClearingBalance, &s.Difference, &s.Status, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning compliance snapshot: %w", err)
		}
		snapshots = append(snapshots, s)
	}
	return snapshots, rows.Err()
}

// ListRecent returns the most recent N snapshots.
func (r *Repository) ListRecent(ctx context.Context, limit int) ([]Snapshot, error) {
	if limit <= 0 {
		limit = 30
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, snapshot_date, total_card_balance, system_reserve, escrow_balance, clearing_balance, difference, status, created_at
		 FROM compliance_snapshots ORDER BY snapshot_date DESC LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("listing recent compliance snapshots: %w", err)
	}
	defer rows.Close()

	var snapshots []Snapshot
	for rows.Next() {
		var s Snapshot
		if err := rows.Scan(&s.ID, &s.SnapshotDate, &s.TotalCardBalance, &s.SystemReserve,
			&s.EscrowBalance, &s.ClearingBalance, &s.Difference, &s.Status, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning compliance snapshot: %w", err)
		}
		snapshots = append(snapshots, s)
	}
	return snapshots, rows.Err()
}

// CountByStatus counts snapshots with a given status (for dashboard alert display).
func (r *Repository) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM compliance_snapshots WHERE status = $1`, status).
		Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("counting compliance snapshots by status %s: %w", status, err)
	}
	return count, nil
}
