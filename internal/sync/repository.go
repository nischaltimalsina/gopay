package sync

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

// GetReceivable returns the merchant receivable record, or nil if not found.
func (r *Repository) GetReceivable(ctx context.Context, merchantID int64) (*MerchantReceivable, error) {
	var mr MerchantReceivable
	err := r.db.QueryRowContext(ctx,
		`SELECT merchant_id, total_synced_amount, total_settled_amount, pending_sync_estimate, last_updated_at
		 FROM merchant_receivables WHERE merchant_id = $1`, merchantID).
		Scan(&mr.MerchantID, &mr.TotalSyncedAmount, &mr.TotalSettledAmount, &mr.PendingSyncEstimate, &mr.LastUpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("getting receivable for merchant %d: %w", merchantID, err)
	}
	return &mr, nil
}

// UpsertReceivable atomically increases total_synced_amount for a merchant.
// Creates the receivable row if it does not exist yet.
func (r *Repository) UpsertReceivable(ctx context.Context, merchantID int64, syncedAmount int64) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO merchant_receivables (merchant_id, total_synced_amount, last_updated_at)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (merchant_id) DO UPDATE
		 SET total_synced_amount = merchant_receivables.total_synced_amount + $2,
		     last_updated_at = $3`,
		merchantID, syncedAmount, now)
	if err != nil {
		return fmt.Errorf("upserting receivable for merchant %d: %w", merchantID, err)
	}
	return nil
}

// ListReceivables returns all merchant receivables, optionally with a minimum outstanding amount.
func (r *Repository) ListReceivables(ctx context.Context) ([]MerchantReceivable, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT merchant_id, total_synced_amount, total_settled_amount, pending_sync_estimate, last_updated_at
		 FROM merchant_receivables ORDER BY merchant_id`)
	if err != nil {
		return nil, fmt.Errorf("listing receivables: %w", err)
	}
	defer rows.Close()

	var receivables []MerchantReceivable
	for rows.Next() {
		var mr MerchantReceivable
		if err := rows.Scan(&mr.MerchantID, &mr.TotalSyncedAmount, &mr.TotalSettledAmount, &mr.PendingSyncEstimate, &mr.LastUpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning receivable: %w", err)
		}
		receivables = append(receivables, mr)
	}
	return receivables, rows.Err()
}
