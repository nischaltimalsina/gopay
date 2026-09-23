package merchant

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

func (r *Repository) Create(ctx context.Context, m *Merchant) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO merchants (name, category, location, status, settlement_bank, float_account_id)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at`,
		m.Name, m.Category, m.Location, m.Status, m.SettlementBank, m.FloatAccountID).
		Scan(&m.ID, &m.CreatedAt)
	if err != nil {
		return fmt.Errorf("creating merchant: %w", err)
	}
	return nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Merchant, error) {
	var m Merchant
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, category, location, status, settlement_bank, float_account_id, created_at
		 FROM merchants WHERE id = $1`, id).
		Scan(&m.ID, &m.Name, &m.Category, &m.Location, &m.Status, &m.SettlementBank, &m.FloatAccountID, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting merchant %d: %w", id, err)
	}
	return &m, nil
}

func (r *Repository) List(ctx context.Context, status string) ([]Merchant, error) {
	query := `SELECT id, name, category, location, status, settlement_bank, float_account_id, created_at FROM merchants`
	var args []any
	if status != "" {
		query += ` WHERE status = $1`
		args = append(args, status)
	}
	query += ` ORDER BY id`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing merchants: %w", err)
	}
	defer rows.Close()

	var merchants []Merchant
	for rows.Next() {
		var m Merchant
		if err := rows.Scan(&m.ID, &m.Name, &m.Category, &m.Location, &m.Status, &m.SettlementBank, &m.FloatAccountID, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning merchant: %w", err)
		}
		merchants = append(merchants, m)
	}
	return merchants, rows.Err()
}

func (r *Repository) Update(ctx context.Context, id int64, req UpdateMerchantRequest) (*Merchant, error) {
	query := `UPDATE merchants SET `
	args := []any{}
	argIdx := 1
	setClauses := []string{}

	if req.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *req.Name)
		argIdx++
	}
	if req.Category != nil {
		setClauses = append(setClauses, fmt.Sprintf("category = $%d", argIdx))
		args = append(args, *req.Category)
		argIdx++
	}
	if req.Location != nil {
		setClauses = append(setClauses, fmt.Sprintf("location = $%d", argIdx))
		args = append(args, *req.Location)
		argIdx++
	}
	if req.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *req.Status)
		argIdx++
	}
	if req.SettlementBank != nil {
		setClauses = append(setClauses, fmt.Sprintf("settlement_bank = $%d", argIdx))
		args = append(args, *req.SettlementBank)
		argIdx++
	}

	if len(setClauses) == 0 {
		return r.GetByID(ctx, id)
	}

	for i, c := range setClauses {
		if i > 0 {
			query += ", "
		}
		query += c
	}
	query += fmt.Sprintf(` WHERE id = $%d RETURNING id, name, category, location, status, settlement_bank, float_account_id, created_at`, argIdx)
	args = append(args, id)

	var m Merchant
	err := r.db.QueryRowContext(ctx, query, args...).
		Scan(&m.ID, &m.Name, &m.Category, &m.Location, &m.Status, &m.SettlementBank, &m.FloatAccountID, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("updating merchant %d: %w", id, err)
	}
	return &m, nil
}
