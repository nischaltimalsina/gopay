package reporting

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Repository handles NRB report persistence and analytics queries.
type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// SaveReport inserts a generated NRB report.
func (r *Repository) SaveReport(ctx context.Context, report *NRBReport) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO nrb_reports (report_type, period_start, period_end, data_json)
		 VALUES ($1, $2, $3, $4::jsonb)
		 RETURNING id, generated_at`,
		report.ReportType, report.PeriodStart, report.PeriodEnd, report.DataJSON,
	).Scan(&report.ID, &report.GeneratedAt)
	if err != nil {
		return fmt.Errorf("saving NRB report: %w", err)
	}
	return nil
}

// GetReport returns a report by ID.
func (r *Repository) GetReport(ctx context.Context, id int64) (*NRBReport, error) {
	var report NRBReport
	err := r.db.QueryRowContext(ctx,
		`SELECT id, report_type, period_start, period_end, generated_at, submitted_at, data_json
		 FROM nrb_reports WHERE id = $1`, id,
	).Scan(&report.ID, &report.ReportType, &report.PeriodStart, &report.PeriodEnd,
		&report.GeneratedAt, &report.SubmittedAt, &report.DataJSON)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("report %d not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("getting NRB report: %w", err)
	}
	return &report, nil
}

// ListReports returns reports filtered by type and/or date range.
func (r *Repository) ListReports(ctx context.Context, reportType string, limit int) ([]NRBReport, error) {
	if limit <= 0 {
		limit = 30
	}
	var rows *sql.Rows
	var err error
	if reportType != "" {
		rows, err = r.db.QueryContext(ctx,
			`SELECT id, report_type, period_start, period_end, generated_at, submitted_at, data_json
			 FROM nrb_reports WHERE report_type = $1
			 ORDER BY generated_at DESC LIMIT $2`, reportType, limit)
	} else {
		rows, err = r.db.QueryContext(ctx,
			`SELECT id, report_type, period_start, period_end, generated_at, submitted_at, data_json
			 FROM nrb_reports ORDER BY generated_at DESC LIMIT $1`, limit)
	}
	if err != nil {
		return nil, fmt.Errorf("listing NRB reports: %w", err)
	}
	defer rows.Close()

	var reports []NRBReport
	for rows.Next() {
		var rpt NRBReport
		if err := rows.Scan(&rpt.ID, &rpt.ReportType, &rpt.PeriodStart, &rpt.PeriodEnd,
			&rpt.GeneratedAt, &rpt.SubmittedAt, &rpt.DataJSON); err != nil {
			return nil, fmt.Errorf("scanning NRB report: %w", err)
		}
		reports = append(reports, rpt)
	}
	return reports, rows.Err()
}

// MarkSubmitted sets the submitted_at timestamp on a report.
func (r *Repository) MarkSubmitted(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE nrb_reports SET submitted_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("marking report submitted: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("report %d not found", id)
	}
	return nil
}

// --- Analytics Queries ---

// GetTransactionStats returns aggregated transaction stats for a period.
func (r *Repository) GetTransactionStats(ctx context.Context, from, to time.Time) (*TransactionAnalytics, error) {
	analytics := &TransactionAnalytics{}

	// Total count and value
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(COUNT(*), 0), COALESCE(SUM(amount), 0)
		 FROM transactions WHERE created_at >= $1 AND created_at < $2`, from, to,
	).Scan(&analytics.TotalCount, &analytics.TotalValue)
	if err != nil {
		return nil, fmt.Errorf("getting transaction totals: %w", err)
	}

	// By type
	rows, err := r.db.QueryContext(ctx,
		`SELECT type, COUNT(*), COALESCE(SUM(amount), 0)
		 FROM transactions WHERE created_at >= $1 AND created_at < $2
		 GROUP BY type ORDER BY type`, from, to)
	if err != nil {
		return nil, fmt.Errorf("getting transaction type breakdown: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var tb TypeBreakdown
		if err := rows.Scan(&tb.Type, &tb.Count, &tb.Value); err != nil {
			return nil, fmt.Errorf("scanning type breakdown: %w", err)
		}
		analytics.ByType = append(analytics.ByType, tb)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return analytics, nil
}

// GetMerchantBreakdown returns transaction stats grouped by merchant for a period.
func (r *Repository) GetMerchantBreakdown(ctx context.Context, from, to time.Time) ([]MerchantBreakdown, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT m.id, m.name, COUNT(t.id), COALESCE(SUM(t.amount), 0)
		 FROM transactions t
		 JOIN terminals term ON t.terminal_id = term.id
		 JOIN merchants m ON term.merchant_id = m.id
		 WHERE t.created_at >= $1 AND t.created_at < $2
		 GROUP BY m.id, m.name
		 ORDER BY SUM(t.amount) DESC`, from, to)
	if err != nil {
		return nil, fmt.Errorf("getting merchant breakdown: %w", err)
	}
	defer rows.Close()

	var results []MerchantBreakdown
	for rows.Next() {
		var mb MerchantBreakdown
		if err := rows.Scan(&mb.MerchantID, &mb.MerchantName, &mb.Count, &mb.Value); err != nil {
			return nil, fmt.Errorf("scanning merchant breakdown: %w", err)
		}
		results = append(results, mb)
	}
	return results, rows.Err()
}

// GetCardTypeBreakdown returns transaction stats grouped by card type for a period.
func (r *Repository) GetCardTypeBreakdown(ctx context.Context, from, to time.Time) ([]CardTypeBreakdown, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT ct.id, ct.name, COUNT(t.id), COALESCE(SUM(t.amount), 0)
		 FROM transactions t
		 JOIN cards c ON t.card_uid = c.uid
		 JOIN card_types ct ON c.card_type_id = ct.id
		 WHERE t.created_at >= $1 AND t.created_at < $2
		 GROUP BY ct.id, ct.name
		 ORDER BY SUM(t.amount) DESC`, from, to)
	if err != nil {
		return nil, fmt.Errorf("getting card type breakdown: %w", err)
	}
	defer rows.Close()

	var results []CardTypeBreakdown
	for rows.Next() {
		var ctb CardTypeBreakdown
		if err := rows.Scan(&ctb.CardTypeID, &ctb.CardTypeName, &ctb.Count, &ctb.Value); err != nil {
			return nil, fmt.Errorf("scanning card type breakdown: %w", err)
		}
		results = append(results, ctb)
	}
	return results, rows.Err()
}

// GetActiveCardCount returns count of active cards.
func (r *Repository) GetActiveCardCount(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM cards WHERE status = 'active'`).Scan(&count)
	return count, err
}

// GetNewCardCount returns count of cards issued in a period.
func (r *Repository) GetNewCardCount(ctx context.Context, from, to time.Time) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM cards WHERE issued_at >= $1 AND issued_at < $2`, from, to).Scan(&count)
	return count, err
}

// GetActiveMerchantCount returns count of active merchants.
func (r *Repository) GetActiveMerchantCount(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM merchants WHERE status = 'active'`).Scan(&count)
	return count, err
}

// GetActiveTerminalCount returns count of active terminals.
func (r *Repository) GetActiveTerminalCount(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM terminals WHERE status = 'active'`).Scan(&count)
	return count, err
}

// GetAgentBalances returns agents with their current float balance.
func (r *Repository) GetAgentBalances(ctx context.Context) ([]struct {
	AgentID   int64
	AgentName string
	Balance   int64
}, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT a.id, a.name, COALESCE(fa.balance, 0)
		 FROM agents a
		 LEFT JOIN float_accounts fa ON fa.entity_type = 'agent' AND fa.entity_id = a.id
		 WHERE a.status = 'active'`)
	if err != nil {
		return nil, fmt.Errorf("getting agent balances: %w", err)
	}
	defer rows.Close()

	var results []struct {
		AgentID   int64
		AgentName string
		Balance   int64
	}
	for rows.Next() {
		var ab struct {
			AgentID   int64
			AgentName string
			Balance   int64
		}
		if err := rows.Scan(&ab.AgentID, &ab.AgentName, &ab.Balance); err != nil {
			return nil, fmt.Errorf("scanning agent balance: %w", err)
		}
		results = append(results, ab)
	}
	return results, rows.Err()
}

// GetClearingAge returns the age of the oldest uncleared item in the clearing account.
func (r *Repository) GetClearingAge(ctx context.Context) (time.Duration, error) {
	var oldestAt *time.Time
	err := r.db.QueryRowContext(ctx,
		`SELECT MIN(created_at) FROM float_ledger_entries
		 WHERE entry_type = 'clearing'
		 AND credit_account_id = (SELECT id FROM float_accounts WHERE entity_type = 'clearing' AND entity_id = 0)`).Scan(&oldestAt)
	if err != nil || oldestAt == nil {
		return 0, err
	}
	return time.Since(*oldestAt), nil
}
