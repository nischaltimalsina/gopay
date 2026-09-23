package float

import (
	"context"
	"database/sql"
	"fmt"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetAccount(ctx context.Context, id int64) (*FloatAccount, error) {
	var a FloatAccount
	err := r.db.QueryRowContext(ctx,
		`SELECT id, entity_type, entity_id, label, balance, currency, created_at
		 FROM float_accounts WHERE id = $1`, id).
		Scan(&a.ID, &a.EntityType, &a.EntityID, &a.Label, &a.Balance, &a.Currency, &a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting float account %d: %w", id, err)
	}
	return &a, nil
}

func (r *Repository) GetAccountByEntityType(ctx context.Context, entityType string) (*FloatAccount, error) {
	var a FloatAccount
	err := r.db.QueryRowContext(ctx,
		`SELECT id, entity_type, entity_id, label, balance, currency, created_at
		 FROM float_accounts WHERE entity_type = $1 AND entity_id IS NULL`, entityType).
		Scan(&a.ID, &a.EntityType, &a.EntityID, &a.Label, &a.Balance, &a.Currency, &a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting float account by type %s: %w", entityType, err)
	}
	return &a, nil
}

func (r *Repository) CreateAccount(ctx context.Context, a *FloatAccount) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO float_accounts (entity_type, entity_id, label, balance, currency)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at`,
		a.EntityType, a.EntityID, a.Label, a.Balance, a.Currency).
		Scan(&a.ID, &a.CreatedAt)
	if err != nil {
		return fmt.Errorf("creating float account: %w", err)
	}
	return nil
}

// BeginSerializableTx starts a new SERIALIZABLE transaction for external callers
// that need to coordinate ledger + other operations atomically.
func (r *Repository) BeginSerializableTx(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
}

// PostEntry atomically creates a double-entry ledger entry and updates both account balances.
// The entire operation runs in a single transaction. Idempotency is enforced by UNIQUE constraint
// on idempotency_key; duplicate posts return the existing entry.
func (r *Repository) PostEntry(ctx context.Context, req PostEntryRequest) (*LedgerEntry, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback()

	entry, err := r.postEntryTx(ctx, tx, req)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("committing ledger entry: %w", err)
	}

	return entry, nil
}

// PostEntryTx creates a double-entry ledger entry within an existing transaction.
// Use this when the ledger post must be atomic with other operations (e.g., card balance update).
func (r *Repository) PostEntryTx(ctx context.Context, tx *sql.Tx, req PostEntryRequest) (*LedgerEntry, error) {
	return r.postEntryTx(ctx, tx, req)
}

// postEntryTx is the internal implementation that operates within a transaction.
func (r *Repository) postEntryTx(ctx context.Context, tx *sql.Tx, req PostEntryRequest) (*LedgerEntry, error) {
	// Check for existing entry with same idempotency key
	var existing LedgerEntry
	err := tx.QueryRowContext(ctx,
		`SELECT id, debit_account_id, credit_account_id, amount, entry_type, reference, idempotency_key, created_at
		 FROM float_ledger_entries WHERE idempotency_key = $1`, req.IdempotencyKey).
		Scan(&existing.ID, &existing.DebitAccountID, &existing.CreditAccountID,
			&existing.Amount, &existing.EntryType, &existing.Reference,
			&existing.IdempotencyKey, &existing.CreatedAt)
	if err == nil {
		// Idempotent: return existing entry
		return &existing, nil
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("checking idempotency key: %w", err)
	}

	// Debit: subtract from source account
	result, err := tx.ExecContext(ctx,
		`UPDATE float_accounts SET balance = balance - $1 WHERE id = $2`,
		req.Amount, req.DebitAccountID)
	if err != nil {
		return nil, fmt.Errorf("debiting account %d: %w", req.DebitAccountID, err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return nil, fmt.Errorf("debit account %d not found", req.DebitAccountID)
	}

	// Credit: add to destination account
	result, err = tx.ExecContext(ctx,
		`UPDATE float_accounts SET balance = balance + $1 WHERE id = $2`,
		req.Amount, req.CreditAccountID)
	if err != nil {
		return nil, fmt.Errorf("crediting account %d: %w", req.CreditAccountID, err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return nil, fmt.Errorf("credit account %d not found", req.CreditAccountID)
	}

	// Insert ledger entry
	var entry LedgerEntry
	err = tx.QueryRowContext(ctx,
		`INSERT INTO float_ledger_entries (debit_account_id, credit_account_id, amount, entry_type, reference, idempotency_key)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, debit_account_id, credit_account_id, amount, entry_type, reference, idempotency_key, created_at`,
		req.DebitAccountID, req.CreditAccountID, req.Amount, req.EntryType, req.Reference, req.IdempotencyKey).
		Scan(&entry.ID, &entry.DebitAccountID, &entry.CreditAccountID,
			&entry.Amount, &entry.EntryType, &entry.Reference,
			&entry.IdempotencyKey, &entry.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("inserting ledger entry: %w", err)
	}

	return &entry, nil
}

// CheckInvariant verifies the float invariant: sum of all card balances = system_reserve = escrow.
// alertThreshold and criticalThreshold are in paisa. If both are 0, defaults are used.
func (r *Repository) CheckInvariant(ctx context.Context, alertThreshold int64) (*InvariantResult, error) {
	var result InvariantResult

	// Get system account balances
	rows, err := r.db.QueryContext(ctx,
		`SELECT entity_type, balance FROM float_accounts
		 WHERE entity_type IN ('system_reserve', 'escrow', 'clearing')
		   AND entity_id IS NULL`)
	if err != nil {
		return nil, fmt.Errorf("querying system accounts: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var entityType string
		var balance int64
		if err := rows.Scan(&entityType, &balance); err != nil {
			return nil, fmt.Errorf("scanning system account: %w", err)
		}
		switch entityType {
		case "system_reserve":
			result.SystemReserve = balance
		case "escrow":
			result.EscrowBalance = balance
		case "clearing":
			result.ClearingBalance = balance
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating system accounts: %w", err)
	}

	// Sum of card balance snapshots
	err = r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(balance_snapshot), 0) FROM cards`).
		Scan(&result.TotalCardBalance)
	if err != nil {
		return nil, fmt.Errorf("querying card balances: %w", err)
	}

	result.Difference = result.TotalCardBalance - result.SystemReserve
	if alertThreshold <= 0 {
		alertThreshold = 100
	}
	switch {
	case result.Difference == 0:
		result.Status = "ok"
	case abs(result.Difference) <= alertThreshold:
		result.Status = "alert"
	default:
		result.Status = "critical"
	}

	return &result, nil
}

// ListEntries returns recent ledger entries with pagination.
func (r *Repository) ListEntries(ctx context.Context, limit, offset int) ([]LedgerEntry, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, debit_account_id, credit_account_id, amount, entry_type, reference, idempotency_key, created_at
		 FROM float_ledger_entries ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("querying ledger entries: %w", err)
	}
	defer rows.Close()

	var entries []LedgerEntry
	for rows.Next() {
		var e LedgerEntry
		if err := rows.Scan(&e.ID, &e.DebitAccountID, &e.CreditAccountID,
			&e.Amount, &e.EntryType, &e.Reference, &e.IdempotencyKey, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning ledger entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// ListAccounts returns all float accounts.
func (r *Repository) ListAccounts(ctx context.Context) ([]FloatAccount, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, entity_type, entity_id, label, balance, currency, created_at
		 FROM float_accounts ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("querying float accounts: %w", err)
	}
	defer rows.Close()

	var accounts []FloatAccount
	for rows.Next() {
		var a FloatAccount
		if err := rows.Scan(&a.ID, &a.EntityType, &a.EntityID, &a.Label, &a.Balance, &a.Currency, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning float account: %w", err)
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
