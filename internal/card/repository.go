package card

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

func (r *Repository) GetByUID(ctx context.Context, uid string) (*Card, error) {
	var c Card
	err := r.db.QueryRowContext(ctx,
		`SELECT id, uid, card_type_id, status, balance_snapshot, issued_at, expires_at, region, agent_id, created_at
		 FROM cards WHERE uid = $1`, uid).
		Scan(&c.ID, &c.UID, &c.CardTypeID, &c.Status, &c.BalanceSnapshot,
			&c.IssuedAt, &c.ExpiresAt, &c.Region, &c.AgentID, &c.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting card by uid %s: %w", uid, err)
	}
	return &c, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Card, error) {
	var c Card
	err := r.db.QueryRowContext(ctx,
		`SELECT id, uid, card_type_id, status, balance_snapshot, issued_at, expires_at, region, agent_id, created_at
		 FROM cards WHERE id = $1`, id).
		Scan(&c.ID, &c.UID, &c.CardTypeID, &c.Status, &c.BalanceSnapshot,
			&c.IssuedAt, &c.ExpiresAt, &c.Region, &c.AgentID, &c.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting card %d: %w", id, err)
	}
	return &c, nil
}

func (r *Repository) List(ctx context.Context, filter ListCardsFilter) ([]Card, error) {
	query := `SELECT id, uid, card_type_id, status, balance_snapshot, issued_at, expires_at, region, agent_id, created_at FROM cards WHERE 1=1`
	var args []any
	argN := 1

	if filter.Status != "" {
		query += fmt.Sprintf(` AND status = $%d`, argN)
		args = append(args, filter.Status)
		argN++
	}
	if filter.CardTypeID > 0 {
		query += fmt.Sprintf(` AND card_type_id = $%d`, argN)
		args = append(args, filter.CardTypeID)
		argN++
	}
	if filter.AgentID > 0 {
		query += fmt.Sprintf(` AND agent_id = $%d`, argN)
		args = append(args, filter.AgentID)
		argN++
	}

	query += ` ORDER BY id DESC LIMIT 200`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing cards: %w", err)
	}
	defer rows.Close()

	var cards []Card
	for rows.Next() {
		var c Card
		if err := rows.Scan(&c.ID, &c.UID, &c.CardTypeID, &c.Status, &c.BalanceSnapshot,
			&c.IssuedAt, &c.ExpiresAt, &c.Region, &c.AgentID, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning card: %w", err)
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}

func (r *Repository) UpdateStatus(ctx context.Context, uid string, status string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE cards SET status = $1 WHERE uid = $2`, status, uid)
	if err != nil {
		return fmt.Errorf("updating card status: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return fmt.Errorf("card %s not found", uid)
	}
	return nil
}

// UpdateBalanceSnapshot atomically adds the given amount to the card's balance_snapshot.
// Returns the new balance. Used for top-up operations.
func (r *Repository) UpdateBalanceSnapshot(ctx context.Context, uid string, amount int64) (int64, error) {
	var newBalance int64
	err := r.db.QueryRowContext(ctx,
		`UPDATE cards SET balance_snapshot = balance_snapshot + $1
		 WHERE uid = $2
		 RETURNING balance_snapshot`, amount, uid).
		Scan(&newBalance)
	if err != nil {
		return 0, fmt.Errorf("updating card balance snapshot: %w", err)
	}
	return newBalance, nil
}

// UpdateBalanceSnapshotTx adds the given amount to the card's balance_snapshot within an existing transaction.
// Use this when the balance update must be atomic with other operations (e.g., ledger posting).
func (r *Repository) UpdateBalanceSnapshotTx(ctx context.Context, tx *sql.Tx, uid string, amount int64) (int64, error) {
	var newBalance int64
	err := tx.QueryRowContext(ctx,
		`UPDATE cards SET balance_snapshot = balance_snapshot + $1
		 WHERE uid = $2
		 RETURNING balance_snapshot`, amount, uid).
		Scan(&newBalance)
	if err != nil {
		return 0, fmt.Errorf("updating card balance snapshot: %w", err)
	}
	return newBalance, nil
}

// GetCardType returns a card type by ID.
func (r *Repository) GetCardType(ctx context.Context, id int64) (*CardType, error) {
	var ct CardType
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, label, color, max_balance, max_debit_per_txn, offline_spend_limit, created_at
		 FROM card_types WHERE id = $1`, id).
		Scan(&ct.ID, &ct.Name, &ct.Label, &ct.Color, &ct.MaxBalance, &ct.MaxDebitPerTxn,
			&ct.OfflineSpendLimit, &ct.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting card type %d: %w", id, err)
	}
	return &ct, nil
}

// ListCardTypes returns all card types.
func (r *Repository) ListCardTypes(ctx context.Context) ([]CardType, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, label, color, max_balance, max_debit_per_txn, offline_spend_limit, created_at
		 FROM card_types ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("listing card types: %w", err)
	}
	defer rows.Close()

	var types []CardType
	for rows.Next() {
		var ct CardType
		if err := rows.Scan(&ct.ID, &ct.Name, &ct.Label, &ct.Color, &ct.MaxBalance, &ct.MaxDebitPerTxn,
			&ct.OfflineSpendLimit, &ct.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning card type: %w", err)
		}
		types = append(types, ct)
	}
	return types, rows.Err()
}
