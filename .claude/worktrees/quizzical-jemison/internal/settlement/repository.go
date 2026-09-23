package settlement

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

// Create inserts a new settlement record.
func (r *Repository) Create(ctx context.Context, s *Settlement) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO settlements (merchant_id, period_start, period_end, total_amount, fee_amount, net_amount, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		s.MerchantID, s.PeriodStart, s.PeriodEnd, s.TotalAmount, s.FeeAmount, s.NetAmount, s.Status).
		Scan(&s.ID, &s.CreatedAt)
	if err != nil {
		return fmt.Errorf("creating settlement: %w", err)
	}
	return nil
}

// GetByID returns a settlement by ID.
func (r *Repository) GetByID(ctx context.Context, id int64) (*Settlement, error) {
	var s Settlement
	err := r.db.QueryRowContext(ctx,
		`SELECT id, merchant_id, period_start, period_end, total_amount, fee_amount, net_amount, status, settled_at, created_at
		 FROM settlements WHERE id = $1`, id).
		Scan(&s.ID, &s.MerchantID, &s.PeriodStart, &s.PeriodEnd, &s.TotalAmount,
			&s.FeeAmount, &s.NetAmount, &s.Status, &s.SettledAt, &s.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting settlement %d: %w", id, err)
	}
	return &s, nil
}

// ListByMerchant returns settlements for a merchant, optionally filtered by status.
func (r *Repository) ListByMerchant(ctx context.Context, merchantID int64, status string) ([]Settlement, error) {
	query := `SELECT id, merchant_id, period_start, period_end, total_amount, fee_amount, net_amount, status, settled_at, created_at
		 FROM settlements WHERE merchant_id = $1`
	args := []any{merchantID}
	if status != "" {
		query += ` AND status = $2`
		args = append(args, status)
	}
	query += ` ORDER BY created_at DESC LIMIT 100`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing settlements for merchant %d: %w", merchantID, err)
	}
	defer rows.Close()

	var settlements []Settlement
	for rows.Next() {
		var s Settlement
		if err := rows.Scan(&s.ID, &s.MerchantID, &s.PeriodStart, &s.PeriodEnd, &s.TotalAmount,
			&s.FeeAmount, &s.NetAmount, &s.Status, &s.SettledAt, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning settlement: %w", err)
		}
		settlements = append(settlements, s)
	}
	return settlements, rows.Err()
}

// ListByStatus returns settlements filtered by status (for admin approval queue).
func (r *Repository) ListByStatus(ctx context.Context, status string) ([]Settlement, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, merchant_id, period_start, period_end, total_amount, fee_amount, net_amount, status, settled_at, created_at
		 FROM settlements WHERE status = $1 ORDER BY created_at DESC LIMIT 200`, status)
	if err != nil {
		return nil, fmt.Errorf("listing settlements by status %s: %w", status, err)
	}
	defer rows.Close()

	var settlements []Settlement
	for rows.Next() {
		var s Settlement
		if err := rows.Scan(&s.ID, &s.MerchantID, &s.PeriodStart, &s.PeriodEnd, &s.TotalAmount,
			&s.FeeAmount, &s.NetAmount, &s.Status, &s.SettledAt, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning settlement: %w", err)
		}
		settlements = append(settlements, s)
	}
	return settlements, rows.Err()
}

// Approve transitions a settlement from pending to approved.
func (r *Repository) Approve(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE settlements SET status = $1 WHERE id = $2 AND status = $3`,
		StatusApproved, id, StatusPending)
	if err != nil {
		return fmt.Errorf("approving settlement %d: %w", id, err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return fmt.Errorf("settlement %d not found or not pending", id)
	}
	return nil
}

// MarkPaid transitions a settlement from approved to paid.
func (r *Repository) MarkPaid(ctx context.Context, id int64) error {
	now := time.Now().UTC()
	result, err := r.db.ExecContext(ctx,
		`UPDATE settlements SET status = $1, settled_at = $2 WHERE id = $3 AND status = $4`,
		StatusPaid, now, id, StatusApproved)
	if err != nil {
		return fmt.Errorf("marking settlement %d paid: %w", id, err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return fmt.Errorf("settlement %d not found or not approved", id)
	}
	return nil
}

// GetSyncedAmountForPeriod returns the total SYNCED transaction amount for a merchant's
// terminals within a settlement period. Only SYNCED transactions are eligible.
func (r *Repository) GetSyncedAmountForPeriod(ctx context.Context, merchantID int64, periodStart, periodEnd time.Time) (int64, error) {
	var total sql.NullInt64
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(t.amount), 0)
		 FROM transactions t
		 JOIN terminals term ON t.terminal_id = term.id
		 WHERE term.merchant_id = $1
		   AND t.status = 'synced'
		   AND t.synced_at >= $2
		   AND t.synced_at < $3`,
		merchantID, periodStart, periodEnd).
		Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("getting synced amount for merchant %d: %w", merchantID, err)
	}
	if total.Valid {
		return total.Int64, nil
	}
	return 0, nil
}

// UpdateSettledAmount atomically adds the settlement amount to the merchant's total_settled_amount.
func (r *Repository) UpdateSettledAmount(ctx context.Context, merchantID int64, amount int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE merchant_receivables
		 SET total_settled_amount = total_settled_amount + $1, last_updated_at = NOW()
		 WHERE merchant_id = $2`, amount, merchantID)
	if err != nil {
		return fmt.Errorf("updating settled amount for merchant %d: %w", merchantID, err)
	}
	return nil
}

// GetMerchantSummary returns settlement totals for a merchant.
func (r *Repository) GetMerchantSummary(ctx context.Context, merchantID int64) (*SettlementSummary, error) {
	var summary SettlementSummary
	err := r.db.QueryRowContext(ctx,
		`SELECT
			COALESCE(SUM(CASE WHEN status = 'pending' THEN net_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'approved' THEN net_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'paid' THEN net_amount ELSE 0 END), 0),
			COUNT(*)
		 FROM settlements WHERE merchant_id = $1`, merchantID).
		Scan(&summary.TotalPending, &summary.TotalApproved, &summary.TotalPaid, &summary.Count)
	if err != nil {
		return nil, fmt.Errorf("getting settlement summary for merchant %d: %w", merchantID, err)
	}
	return &summary, nil
}

// GetMerchantsWithReceivables returns merchant IDs that have outstanding (unmatched) synced amounts.
func (r *Repository) GetMerchantsWithReceivables(ctx context.Context) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT merchant_id FROM merchant_receivables
		 WHERE total_synced_amount > total_settled_amount
		 ORDER BY merchant_id`)
	if err != nil {
		return nil, fmt.Errorf("getting merchants with receivables: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scanning merchant id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// --- Bank settlement file methods ---

// CreateSettlementFile inserts a new settlement file record.
func (r *Repository) CreateSettlementFile(ctx context.Context, f *SettlementFile) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO settlement_files (filename, file_format, total_records, total_amount, total_fees, total_net, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		f.Filename, f.FileFormat, f.TotalRecords, f.TotalAmount, f.TotalFees, f.TotalNet, f.Status).
		Scan(&f.ID, &f.CreatedAt)
	if err != nil {
		return fmt.Errorf("creating settlement file: %w", err)
	}
	return nil
}

// GetSettlementFile returns a settlement file by ID.
func (r *Repository) GetSettlementFile(ctx context.Context, id int64) (*SettlementFile, error) {
	var f SettlementFile
	err := r.db.QueryRowContext(ctx,
		`SELECT id, filename, file_format, total_records, total_amount, total_fees, total_net,
		        status, sent_at, confirmed_at, error_message, created_at
		 FROM settlement_files WHERE id = $1`, id).
		Scan(&f.ID, &f.Filename, &f.FileFormat, &f.TotalRecords, &f.TotalAmount, &f.TotalFees,
			&f.TotalNet, &f.Status, &f.SentAt, &f.ConfirmedAt, &f.ErrorMessage, &f.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting settlement file %d: %w", id, err)
	}
	return &f, nil
}

// ListSettlementFiles returns settlement files, optionally filtered by status.
func (r *Repository) ListSettlementFiles(ctx context.Context, status string) ([]SettlementFile, error) {
	query := `SELECT id, filename, file_format, total_records, total_amount, total_fees, total_net,
	                 status, sent_at, confirmed_at, error_message, created_at
	          FROM settlement_files`
	args := []any{}
	if status != "" {
		query += ` WHERE status = $1`
		args = append(args, status)
	}
	query += ` ORDER BY created_at DESC LIMIT 100`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing settlement files: %w", err)
	}
	defer rows.Close()

	var files []SettlementFile
	for rows.Next() {
		var f SettlementFile
		if err := rows.Scan(&f.ID, &f.Filename, &f.FileFormat, &f.TotalRecords, &f.TotalAmount,
			&f.TotalFees, &f.TotalNet, &f.Status, &f.SentAt, &f.ConfirmedAt,
			&f.ErrorMessage, &f.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning settlement file: %w", err)
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

// MarkFileSent transitions a settlement file to sent status.
func (r *Repository) MarkFileSent(ctx context.Context, id int64) error {
	now := time.Now().UTC()
	result, err := r.db.ExecContext(ctx,
		`UPDATE settlement_files SET status = $1, sent_at = $2
		 WHERE id = $3 AND status = $4`,
		FileStatusSent, now, id, FileStatusGenerated)
	if err != nil {
		return fmt.Errorf("marking file %d sent: %w", id, err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return fmt.Errorf("settlement file %d not found or not in generated status", id)
	}
	return nil
}

// ConfirmFile transitions a settlement file to confirmed status.
func (r *Repository) ConfirmFile(ctx context.Context, id int64) error {
	now := time.Now().UTC()
	result, err := r.db.ExecContext(ctx,
		`UPDATE settlement_files SET status = $1, confirmed_at = $2
		 WHERE id = $3 AND status = $4`,
		FileStatusConfirmed, now, id, FileStatusSent)
	if err != nil {
		return fmt.Errorf("confirming file %d: %w", id, err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return fmt.Errorf("settlement file %d not found or not in sent status", id)
	}
	return nil
}

// LinkSettlementToFile associates a settlement with its bank file and reference.
func (r *Repository) LinkSettlementToFile(ctx context.Context, settlementID, fileID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE settlements SET bank_file_id = $1 WHERE id = $2`,
		fileID, settlementID)
	if err != nil {
		return fmt.Errorf("linking settlement %d to file %d: %w", settlementID, fileID, err)
	}
	return nil
}

// SetBankReference records the bank confirmation reference on a settlement.
func (r *Repository) SetBankReference(ctx context.Context, settlementID int64, ref string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE settlements SET bank_reference = $1, bank_confirmed_at = $2 WHERE id = $3`,
		ref, now, settlementID)
	if err != nil {
		return fmt.Errorf("setting bank reference for settlement %d: %w", settlementID, err)
	}
	return nil
}

// MarkFailed transitions a settlement from approved to failed with a reason.
func (r *Repository) MarkFailed(ctx context.Context, id int64, reason string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE settlements SET status = $1, failure_reason = $2
		 WHERE id = $3 AND status = $4`,
		StatusFailed, reason, id, StatusApproved)
	if err != nil {
		return fmt.Errorf("marking settlement %d failed: %w", id, err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return fmt.Errorf("settlement %d not found or not approved", id)
	}
	return nil
}

// ListByFileID returns all settlements linked to a specific bank file.
func (r *Repository) ListByFileID(ctx context.Context, fileID int64) ([]Settlement, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, merchant_id, period_start, period_end, total_amount, fee_amount, net_amount, status, settled_at, created_at
		 FROM settlements WHERE bank_file_id = $1 ORDER BY id`, fileID)
	if err != nil {
		return nil, fmt.Errorf("listing settlements for file %d: %w", fileID, err)
	}
	defer rows.Close()

	var settlements []Settlement
	for rows.Next() {
		var s Settlement
		if err := rows.Scan(&s.ID, &s.MerchantID, &s.PeriodStart, &s.PeriodEnd, &s.TotalAmount,
			&s.FeeAmount, &s.NetAmount, &s.Status, &s.SettledAt, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning settlement: %w", err)
		}
		settlements = append(settlements, s)
	}
	return settlements, rows.Err()
}

// GetApprovedSettlementsForFile returns approved settlements with merchant info for file generation.
func (r *Repository) GetApprovedSettlementsForFile(ctx context.Context) ([]SettlementFileRecord, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT s.id, s.merchant_id, m.name, m.settlement_bank,
		        s.period_start, s.period_end, s.total_amount, s.fee_amount, s.net_amount
		 FROM settlements s
		 JOIN merchants m ON s.merchant_id = m.id
		 WHERE s.status = 'approved' AND s.bank_file_id IS NULL
		 ORDER BY s.merchant_id, s.period_start`)
	if err != nil {
		return nil, fmt.Errorf("getting approved settlements: %w", err)
	}
	defer rows.Close()

	var records []SettlementFileRecord
	for rows.Next() {
		var r SettlementFileRecord
		var periodStart, periodEnd time.Time
		if err := rows.Scan(&r.SettlementID, &r.MerchantID, &r.MerchantName, &r.SettlementBank,
			&periodStart, &periodEnd, &r.TotalAmount, &r.FeeAmount, &r.NetAmount); err != nil {
			return nil, fmt.Errorf("scanning settlement record: %w", err)
		}
		r.PeriodStart = periodStart.Format(time.DateOnly)
		r.PeriodEnd = periodEnd.Format(time.DateOnly)
		records = append(records, r)
	}
	return records, rows.Err()
}
