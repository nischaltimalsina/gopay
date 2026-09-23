package concession

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Repository handles concession rule persistence.
type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Create inserts a new concession rule.
func (r *Repository) Create(ctx context.Context, rule *ConcessionRule) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO concession_rules (card_type_id, merchant_category, discount_type, discount_value, active)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at`,
		rule.CardTypeID, rule.MerchantCategory, rule.DiscountType, rule.DiscountValue, rule.Active,
	).Scan(&rule.ID, &rule.CreatedAt)
	if err != nil {
		return fmt.Errorf("creating concession rule: %w", err)
	}
	return nil
}

// GetByID returns a concession rule by ID.
func (r *Repository) GetByID(ctx context.Context, id int64) (*ConcessionRule, error) {
	var rule ConcessionRule
	err := r.db.QueryRowContext(ctx,
		`SELECT id, card_type_id, merchant_category, discount_type, discount_value, active, created_at
		 FROM concession_rules WHERE id = $1`, id,
	).Scan(&rule.ID, &rule.CardTypeID, &rule.MerchantCategory, &rule.DiscountType, &rule.DiscountValue, &rule.Active, &rule.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("concession rule %d not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("getting concession rule: %w", err)
	}
	return &rule, nil
}

// Update modifies an existing concession rule.
func (r *Repository) Update(ctx context.Context, id int64, req UpdateRuleRequest) error {
	var setClauses []string
	var args []any
	idx := 1

	if req.DiscountType != nil {
		setClauses = append(setClauses, fmt.Sprintf("discount_type = $%d", idx))
		args = append(args, *req.DiscountType)
		idx++
	}
	if req.DiscountValue != nil {
		setClauses = append(setClauses, fmt.Sprintf("discount_value = $%d", idx))
		args = append(args, *req.DiscountValue)
		idx++
	}
	if req.Active != nil {
		setClauses = append(setClauses, fmt.Sprintf("active = $%d", idx))
		args = append(args, *req.Active)
		idx++
	}

	if len(setClauses) == 0 {
		return fmt.Errorf("no fields to update")
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE concession_rules SET %s WHERE id = $%d", strings.Join(setClauses, ", "), idx)

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("updating concession rule: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("concession rule %d not found", id)
	}
	return nil
}

// Delete soft-deletes a concession rule by setting active=false.
func (r *Repository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE concession_rules SET active = false WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("deleting concession rule: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("concession rule %d not found", id)
	}
	return nil
}

// FindRule looks up the best active rule for a card type + merchant category.
// Returns nil if no matching rule exists (no discount applies).
func (r *Repository) FindRule(ctx context.Context, cardTypeID int64, merchantCategory string) (*ConcessionRule, error) {
	var rule ConcessionRule
	err := r.db.QueryRowContext(ctx,
		`SELECT id, card_type_id, merchant_category, discount_type, discount_value, active, created_at
		 FROM concession_rules
		 WHERE card_type_id = $1 AND merchant_category = $2 AND active = true
		 LIMIT 1`,
		cardTypeID, merchantCategory,
	).Scan(&rule.ID, &rule.CardTypeID, &rule.MerchantCategory, &rule.DiscountType, &rule.DiscountValue, &rule.Active, &rule.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil // no rule = no discount
	}
	if err != nil {
		return nil, fmt.Errorf("finding concession rule: %w", err)
	}
	return &rule, nil
}

// List returns concession rules with optional filters.
func (r *Repository) List(ctx context.Context, filter ListRulesFilter) ([]ConcessionRule, error) {
	query := `SELECT id, card_type_id, merchant_category, discount_type, discount_value, active, created_at
			  FROM concession_rules`
	var conditions []string
	var args []any
	idx := 1

	if filter.CardTypeID > 0 {
		conditions = append(conditions, fmt.Sprintf("card_type_id = $%d", idx))
		args = append(args, filter.CardTypeID)
		idx++
	}
	if filter.MerchantCategory != "" {
		conditions = append(conditions, fmt.Sprintf("merchant_category = $%d", idx))
		args = append(args, filter.MerchantCategory)
		idx++
	}
	if filter.ActiveOnly {
		conditions = append(conditions, "active = true")
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY card_type_id, merchant_category"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing concession rules: %w", err)
	}
	defer rows.Close()

	var rules []ConcessionRule
	for rows.Next() {
		var rule ConcessionRule
		if err := rows.Scan(&rule.ID, &rule.CardTypeID, &rule.MerchantCategory, &rule.DiscountType, &rule.DiscountValue, &rule.Active, &rule.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning concession rule: %w", err)
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

// ListActiveForSync returns all active rules for POS sync download.
func (r *Repository) ListActiveForSync(ctx context.Context) ([]ConcessionRule, error) {
	return r.List(ctx, ListRulesFilter{ActiveOnly: true})
}
