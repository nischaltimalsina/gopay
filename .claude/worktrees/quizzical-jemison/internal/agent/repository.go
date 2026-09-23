package agent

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

func (r *Repository) Create(ctx context.Context, a *Agent) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO agents (name, location, status, float_account_id)
		 VALUES ($1, $2, $3, $4) RETURNING id, created_at`,
		a.Name, a.Location, a.Status, a.FloatAccountID).
		Scan(&a.ID, &a.CreatedAt)
	if err != nil {
		return fmt.Errorf("creating agent: %w", err)
	}
	return nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Agent, error) {
	var a Agent
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, location, status, float_account_id, created_at
		 FROM agents WHERE id = $1`, id).
		Scan(&a.ID, &a.Name, &a.Location, &a.Status, &a.FloatAccountID, &a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting agent %d: %w", id, err)
	}
	return &a, nil
}

func (r *Repository) List(ctx context.Context, status string) ([]Agent, error) {
	query := `SELECT id, name, location, status, float_account_id, created_at FROM agents`
	var args []any
	if status != "" {
		query += ` WHERE status = $1`
		args = append(args, status)
	}
	query += ` ORDER BY id`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing agents: %w", err)
	}
	defer rows.Close()

	var agents []Agent
	for rows.Next() {
		var a Agent
		if err := rows.Scan(&a.ID, &a.Name, &a.Location, &a.Status, &a.FloatAccountID, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning agent: %w", err)
		}
		agents = append(agents, a)
	}
	return agents, rows.Err()
}

func (r *Repository) Update(ctx context.Context, id int64, req UpdateAgentRequest) (*Agent, error) {
	// Build dynamic update
	query := `UPDATE agents SET `
	args := []any{}
	argIdx := 1
	setClauses := []string{}

	if req.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *req.Name)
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

	if len(setClauses) == 0 {
		return r.GetByID(ctx, id)
	}

	for i, c := range setClauses {
		if i > 0 {
			query += ", "
		}
		query += c
	}
	query += fmt.Sprintf(` WHERE id = $%d RETURNING id, name, location, status, float_account_id, created_at`, argIdx)
	args = append(args, id)

	var a Agent
	err := r.db.QueryRowContext(ctx, query, args...).
		Scan(&a.ID, &a.Name, &a.Location, &a.Status, &a.FloatAccountID, &a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("updating agent %d: %w", id, err)
	}
	return &a, nil
}
