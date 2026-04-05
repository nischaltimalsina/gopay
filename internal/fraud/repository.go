package fraud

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

// Create inserts a new fraud alert.
func (r *Repository) Create(ctx context.Context, a *FraudAlert) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO fraud_alerts (alert_type, severity, card_uid, terminal_id, merchant_id, details, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		a.AlertType, a.Severity, a.CardUID, a.TerminalID, a.MerchantID, a.Details, a.Status).
		Scan(&a.ID, &a.CreatedAt)
	if err != nil {
		return fmt.Errorf("creating fraud alert: %w", err)
	}
	return nil
}

// GetByID returns a fraud alert by ID.
func (r *Repository) GetByID(ctx context.Context, id int64) (*FraudAlert, error) {
	var a FraudAlert
	err := r.db.QueryRowContext(ctx,
		`SELECT id, alert_type, severity, card_uid, terminal_id, merchant_id, details, status,
		        resolved_by, resolved_at, resolution_note, created_at
		 FROM fraud_alerts WHERE id = $1`, id).
		Scan(&a.ID, &a.AlertType, &a.Severity, &a.CardUID, &a.TerminalID, &a.MerchantID,
			&a.Details, &a.Status, &a.ResolvedBy, &a.ResolvedAt, &a.ResolutionNote, &a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting fraud alert %d: %w", id, err)
	}
	return &a, nil
}

// List returns fraud alerts matching the filter.
func (r *Repository) List(ctx context.Context, f AlertFilter) ([]FraudAlert, error) {
	query := `SELECT id, alert_type, severity, card_uid, terminal_id, merchant_id, details, status,
	                 resolved_by, resolved_at, resolution_note, created_at
	          FROM fraud_alerts WHERE 1=1`
	args := []any{}
	argN := 1

	if f.AlertType != "" {
		query += fmt.Sprintf(` AND alert_type = $%d`, argN)
		args = append(args, f.AlertType)
		argN++
	}
	if f.Severity != "" {
		query += fmt.Sprintf(` AND severity = $%d`, argN)
		args = append(args, f.Severity)
		argN++
	}
	if f.Status != "" {
		query += fmt.Sprintf(` AND status = $%d`, argN)
		args = append(args, f.Status)
		argN++
	}
	if f.CardUID != "" {
		query += fmt.Sprintf(` AND card_uid = $%d`, argN)
		args = append(args, f.CardUID)
		argN++
	}
	if f.TerminalID != nil {
		query += fmt.Sprintf(` AND terminal_id = $%d`, argN)
		args = append(args, *f.TerminalID)
		argN++
	}
	if f.MerchantID != nil {
		query += fmt.Sprintf(` AND merchant_id = $%d`, argN)
		args = append(args, *f.MerchantID)
		argN++
	}

	query += ` ORDER BY created_at DESC`

	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	query += fmt.Sprintf(` LIMIT $%d`, argN)
	args = append(args, limit)
	argN++

	if f.Offset > 0 {
		query += fmt.Sprintf(` OFFSET $%d`, argN)
		args = append(args, f.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing fraud alerts: %w", err)
	}
	defer rows.Close()

	var alerts []FraudAlert
	for rows.Next() {
		var a FraudAlert
		if err := rows.Scan(&a.ID, &a.AlertType, &a.Severity, &a.CardUID, &a.TerminalID,
			&a.MerchantID, &a.Details, &a.Status, &a.ResolvedBy, &a.ResolvedAt,
			&a.ResolutionNote, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning fraud alert: %w", err)
		}
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

// UpdateStatus transitions the alert to a new status (investigating, resolved, false_positive).
func (r *Repository) UpdateStatus(ctx context.Context, id int64, status, resolvedBy, note string) error {
	var err error
	if status == StatusResolved || status == StatusFalsePositive {
		now := time.Now().UTC()
		result, e := r.db.ExecContext(ctx,
			`UPDATE fraud_alerts SET status = $1, resolved_by = $2, resolved_at = $3, resolution_note = $4
			 WHERE id = $5`,
			status, resolvedBy, now, note, id)
		err = e
		if err == nil {
			if n, _ := result.RowsAffected(); n == 0 {
				return fmt.Errorf("fraud alert %d not found", id)
			}
		}
	} else {
		result, e := r.db.ExecContext(ctx,
			`UPDATE fraud_alerts SET status = $1 WHERE id = $2`,
			status, id)
		err = e
		if err == nil {
			if n, _ := result.RowsAffected(); n == 0 {
				return fmt.Errorf("fraud alert %d not found", id)
			}
		}
	}
	if err != nil {
		return fmt.Errorf("updating fraud alert %d status: %w", id, err)
	}
	return nil
}

// CountByStatus returns alert counts grouped by status.
func (r *Repository) CountByStatus(ctx context.Context) (*AlertCounts, error) {
	var c AlertCounts
	err := r.db.QueryRowContext(ctx,
		`SELECT
			COALESCE(SUM(CASE WHEN status = 'open' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'investigating' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'resolved' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'false_positive' THEN 1 ELSE 0 END), 0),
			COUNT(*)
		 FROM fraud_alerts`).
		Scan(&c.Open, &c.Investigating, &c.Resolved, &c.FalsePositive, &c.Total)
	if err != nil {
		return nil, fmt.Errorf("counting fraud alerts: %w", err)
	}
	return &c, nil
}

// ExistsRecent checks if a similar alert was already created recently (dedup window).
func (r *Repository) ExistsRecent(ctx context.Context, alertType string, cardUID *string, terminalID *int64, window time.Duration) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM fraud_alerts WHERE alert_type = $1 AND created_at > $2`
	args := []any{alertType, time.Now().UTC().Add(-window)}
	argN := 3

	if cardUID != nil {
		query += fmt.Sprintf(` AND card_uid = $%d`, argN)
		args = append(args, *cardUID)
		argN++
	}
	if terminalID != nil {
		query += fmt.Sprintf(` AND terminal_id = $%d`, argN)
		args = append(args, *terminalID)
	}
	query += `)`

	var exists bool
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&exists); err != nil {
		return false, fmt.Errorf("checking recent alert: %w", err)
	}
	return exists, nil
}

// --- Detection queries ---

// FindCounterGaps finds cards where the transaction card_counter has jumps >= threshold.
// This detects offline transactions that were never synced (potential replay or lost txns).
func (r *Repository) FindCounterGaps(ctx context.Context, gapThreshold int64) ([]CounterGapRow, error) {
	rows, err := r.db.QueryContext(ctx,
		`WITH ordered_txns AS (
			SELECT card_uid, terminal_id, id as txn_id, card_counter,
			       LAG(card_counter) OVER (PARTITION BY card_uid ORDER BY card_counter) as prev_counter
			FROM transactions
			WHERE status IN ('synced', 'pending_sync')
		)
		SELECT card_uid, terminal_id, prev_counter + 1 AS expected_counter,
		       card_counter AS actual_counter,
		       card_counter - prev_counter - 1 AS gap_size,
		       txn_id AS last_txn_id
		FROM ordered_txns
		WHERE prev_counter IS NOT NULL
		  AND card_counter - prev_counter > $1
		ORDER BY gap_size DESC
		LIMIT 100`, gapThreshold)
	if err != nil {
		return nil, fmt.Errorf("finding counter gaps: %w", err)
	}
	defer rows.Close()

	var gaps []CounterGapRow
	for rows.Next() {
		var g CounterGapRow
		if err := rows.Scan(&g.CardUID, &g.TerminalID, &g.ExpectedCounter,
			&g.ActualCounter, &g.GapSize, &g.LastTxnID); err != nil {
			return nil, fmt.Errorf("scanning counter gap: %w", err)
		}
		gaps = append(gaps, g)
	}
	return gaps, rows.Err()
}

// FindSilentTerminals finds active terminals that haven't synced in silentDays.
func (r *Repository) FindSilentTerminals(ctx context.Context, silentDays int) ([]SilentTerminalRow, error) {
	cutoff := time.Now().UTC().AddDate(0, 0, -silentDays)
	rows, err := r.db.QueryContext(ctx,
		`SELECT t.id, t.merchant_id, t.device_id, t.last_sync_at,
		        EXTRACT(DAY FROM NOW() - t.last_sync_at)::INT AS days_silent
		 FROM terminals t
		 WHERE t.status = 'active'
		   AND t.last_sync_at IS NOT NULL
		   AND t.last_sync_at < $1
		 ORDER BY days_silent DESC
		 LIMIT 100`, cutoff)
	if err != nil {
		return nil, fmt.Errorf("finding silent terminals: %w", err)
	}
	defer rows.Close()

	var terminals []SilentTerminalRow
	for rows.Next() {
		var t SilentTerminalRow
		if err := rows.Scan(&t.TerminalID, &t.MerchantID, &t.DeviceID,
			&t.LastSyncAt, &t.DaysSilent); err != nil {
			return nil, fmt.Errorf("scanning silent terminal: %w", err)
		}
		terminals = append(terminals, t)
	}
	return terminals, rows.Err()
}

// FindVelocityViolations finds cards with too many transactions in a time window.
func (r *Repository) FindVelocityViolations(ctx context.Context, windowMinutes int, txnThreshold, amtThreshold int64) ([]VelocityRow, error) {
	windowStart := time.Now().UTC().Add(-time.Duration(windowMinutes) * time.Minute)
	rows, err := r.db.QueryContext(ctx,
		`SELECT card_uid, terminal_id, COUNT(*) AS txn_count, SUM(amount) AS total_amount
		 FROM transactions
		 WHERE created_at > $1
		   AND status IN ('synced', 'pending_sync')
		 GROUP BY card_uid, terminal_id
		 HAVING COUNT(*) > $2 OR SUM(amount) > $3
		 ORDER BY txn_count DESC
		 LIMIT 100`, windowStart, txnThreshold, amtThreshold)
	if err != nil {
		return nil, fmt.Errorf("finding velocity violations: %w", err)
	}
	defer rows.Close()

	var violations []VelocityRow
	for rows.Next() {
		var v VelocityRow
		if err := rows.Scan(&v.CardUID, &v.TerminalID, &v.TxnCount, &v.TotalAmount); err != nil {
			return nil, fmt.Errorf("scanning velocity violation: %w", err)
		}
		violations = append(violations, v)
	}
	return violations, rows.Err()
}
