package transaction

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

// Create inserts a new transaction. Uses card_uid+card_counter uniqueness
// to deduplicate (ON CONFLICT DO NOTHING). Returns true if inserted.
func (r *Repository) Create(ctx context.Context, txn *Transaction) (bool, error) {
	var id int64
	var createdAt time.Time
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO transactions (card_uid, terminal_id, amount, type, mac, sequence_no, card_counter, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 ON CONFLICT (card_uid, card_counter) DO NOTHING
		 RETURNING id, created_at`,
		txn.CardUID, txn.TerminalID, txn.Amount, txn.Type, txn.MAC,
		txn.SequenceNo, txn.CardCounter, txn.Status, txn.CreatedAt).
		Scan(&id, &createdAt)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("creating transaction: %w", err)
	}
	txn.ID = id
	txn.CreatedAt = createdAt
	return true, nil
}

// GetByID retrieves a transaction by its database ID.
func (r *Repository) GetByID(ctx context.Context, id int64) (*Transaction, error) {
	var txn Transaction
	err := r.db.QueryRowContext(ctx,
		`SELECT id, card_uid, terminal_id, amount, type, mac, sequence_no, card_counter, status, created_at, synced_at
		 FROM transactions WHERE id = $1`, id).
		Scan(&txn.ID, &txn.CardUID, &txn.TerminalID, &txn.Amount, &txn.Type, &txn.MAC,
			&txn.SequenceNo, &txn.CardCounter, &txn.Status, &txn.CreatedAt, &txn.SyncedAt)
	if err != nil {
		return nil, fmt.Errorf("getting transaction %d: %w", id, err)
	}
	return &txn, nil
}

// GetByCardCounter retrieves a transaction by card_uid and card_counter (unique).
func (r *Repository) GetByCardCounter(ctx context.Context, cardUID string, counter int64) (*Transaction, error) {
	var txn Transaction
	err := r.db.QueryRowContext(ctx,
		`SELECT id, card_uid, terminal_id, amount, type, mac, sequence_no, card_counter, status, created_at, synced_at
		 FROM transactions WHERE card_uid = $1 AND card_counter = $2`, cardUID, counter).
		Scan(&txn.ID, &txn.CardUID, &txn.TerminalID, &txn.Amount, &txn.Type, &txn.MAC,
			&txn.SequenceNo, &txn.CardCounter, &txn.Status, &txn.CreatedAt, &txn.SyncedAt)
	if err != nil {
		return nil, fmt.Errorf("getting transaction card=%s counter=%d: %w", cardUID, counter, err)
	}
	return &txn, nil
}

// List retrieves transactions with optional filtering.
func (r *Repository) List(ctx context.Context, filter TransactionFilter) ([]Transaction, error) {
	query := `SELECT id, card_uid, terminal_id, amount, type, mac, sequence_no, card_counter, status, created_at, synced_at
		 FROM transactions WHERE 1=1`
	args := []any{}
	argIdx := 1

	if filter.CardUID != "" {
		query += fmt.Sprintf(" AND card_uid = $%d", argIdx)
		args = append(args, filter.CardUID)
		argIdx++
	}
	if filter.TerminalID != nil {
		query += fmt.Sprintf(" AND terminal_id = $%d", argIdx)
		args = append(args, *filter.TerminalID)
		argIdx++
	}
	if filter.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, filter.Status)
		argIdx++
	}
	query += " ORDER BY id DESC"

	limit := filter.Limit
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	query += fmt.Sprintf(" LIMIT $%d", argIdx)
	args = append(args, limit)
	argIdx++

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, filter.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing transactions: %w", err)
	}
	defer rows.Close()

	var txns []Transaction
	for rows.Next() {
		var txn Transaction
		if err := rows.Scan(&txn.ID, &txn.CardUID, &txn.TerminalID, &txn.Amount, &txn.Type, &txn.MAC,
			&txn.SequenceNo, &txn.CardCounter, &txn.Status, &txn.CreatedAt, &txn.SyncedAt); err != nil {
			return nil, fmt.Errorf("scanning transaction: %w", err)
		}
		txns = append(txns, txn)
	}
	return txns, rows.Err()
}

// MarkSynced updates a transaction status to synced.
func (r *Repository) MarkSynced(ctx context.Context, id int64) error {
	now := time.Now().UTC()
	result, err := r.db.ExecContext(ctx,
		`UPDATE transactions SET status = $1, synced_at = $2 WHERE id = $3 AND status = $4`,
		StatusSynced, now, id, StatusPendingSync)
	if err != nil {
		return fmt.Errorf("marking transaction %d synced: %w", id, err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("transaction %d not found or already synced", id)
	}
	return nil
}

// MarkDisputed updates a transaction status to disputed.
func (r *Repository) MarkDisputed(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE transactions SET status = $1 WHERE id = $2`,
		StatusDisputed, id)
	if err != nil {
		return fmt.Errorf("marking transaction %d disputed: %w", id, err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("transaction %d not found", id)
	}
	return nil
}

// GetLastCounterForCard returns the highest card_counter for a given card_uid.
// Returns 0 if no transactions exist for this card.
func (r *Repository) GetLastCounterForCard(ctx context.Context, cardUID string) (int64, error) {
	var counter sql.NullInt64
	err := r.db.QueryRowContext(ctx,
		`SELECT MAX(card_counter) FROM transactions WHERE card_uid = $1`, cardUID).
		Scan(&counter)
	if err != nil {
		return 0, fmt.Errorf("getting last counter for card %s: %w", cardUID, err)
	}
	if counter.Valid == false {
		return 0, nil
	}
	return counter.Int64, nil
}

// CountByTerminal returns the count of transactions for a terminal with optional status filter.
func (r *Repository) CountByTerminal(ctx context.Context, terminalID int64, status string) (int64, error) {
	query := `SELECT COUNT(*) FROM transactions WHERE terminal_id = $1`
	args := []any{terminalID}
	if status != "" {
		query += " AND status = $2"
		args = append(args, status)
	}
	var count int64
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("counting transactions for terminal %d: %w", terminalID, err)
	}
	return count, nil
}
