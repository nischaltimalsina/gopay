package settlement

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"log/slog"
	"strconv"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// CalculateSettlement calculates a settlement for a merchant based on SYNCED transactions
// in the given period. Creates a PENDING settlement record.
// Flow: validate period -> query synced txn total -> calculate fee -> create settlement
func (s *Service) CalculateSettlement(ctx context.Context, req CalculateSettlementRequest) (*Settlement, error) {
	if req.MerchantID <= 0 {
		return nil, fmt.Errorf("merchant_id is required")
	}
	if req.PeriodEnd.Before(req.PeriodStart) || req.PeriodEnd.Equal(req.PeriodStart) {
		return nil, fmt.Errorf("period_end must be after period_start")
	}
	if req.PeriodEnd.After(time.Now().UTC()) {
		return nil, fmt.Errorf("period_end cannot be in the future")
	}

	feeRate := req.FeeRateBps
	if feeRate <= 0 {
		feeRate = DefaultFeeRateBps
	}

	// Query total SYNCED transaction amount for this merchant in the period
	totalAmount, err := s.repo.GetSyncedAmountForPeriod(ctx, req.MerchantID, req.PeriodStart, req.PeriodEnd)
	if err != nil {
		return nil, fmt.Errorf("calculating synced amount: %w", err)
	}

	if totalAmount == 0 {
		return nil, fmt.Errorf("no synced transactions for merchant %d in period %s to %s",
			req.MerchantID, req.PeriodStart.Format(time.DateOnly), req.PeriodEnd.Format(time.DateOnly))
	}

	// Calculate fee and net amount (all in paisa)
	feeAmount := (totalAmount * feeRate) / 10000
	netAmount := totalAmount - feeAmount

	settlement := &Settlement{
		MerchantID:  req.MerchantID,
		PeriodStart: req.PeriodStart,
		PeriodEnd:   req.PeriodEnd,
		TotalAmount: totalAmount,
		FeeAmount:   feeAmount,
		NetAmount:   netAmount,
		Status:      StatusPending,
	}

	if err := s.repo.Create(ctx, settlement); err != nil {
		return nil, fmt.Errorf("creating settlement record: %w", err)
	}

	slog.Info("settlement calculated",
		"settlement_id", settlement.ID,
		"merchant_id", req.MerchantID,
		"total_amount", totalAmount,
		"fee_amount", feeAmount,
		"net_amount", netAmount,
		"period", fmt.Sprintf("%s to %s", req.PeriodStart.Format(time.DateOnly), req.PeriodEnd.Format(time.DateOnly)))

	return settlement, nil
}

// ApproveSettlement transitions a settlement from PENDING to APPROVED.
func (s *Service) ApproveSettlement(ctx context.Context, settlementID int64, req ApproveRequest) error {
	if req.ApprovedBy == "" {
		return fmt.Errorf("approved_by is required")
	}

	settlement, err := s.repo.GetByID(ctx, settlementID)
	if err != nil {
		return fmt.Errorf("settlement not found: %w", err)
	}
	if settlement.Status != StatusPending {
		return fmt.Errorf("settlement %d is %s, can only approve pending settlements", settlementID, settlement.Status)
	}

	if err := s.repo.Approve(ctx, settlementID); err != nil {
		return fmt.Errorf("approving settlement: %w", err)
	}

	slog.Info("settlement approved",
		"settlement_id", settlementID,
		"merchant_id", settlement.MerchantID,
		"net_amount", settlement.NetAmount,
		"approved_by", req.ApprovedBy)

	return nil
}

// MarkSettlementPaid transitions a settlement from APPROVED to PAID and updates merchant receivables.
func (s *Service) MarkSettlementPaid(ctx context.Context, settlementID int64) error {
	settlement, err := s.repo.GetByID(ctx, settlementID)
	if err != nil {
		return fmt.Errorf("settlement not found: %w", err)
	}
	if settlement.Status != StatusApproved {
		return fmt.Errorf("settlement %d is %s, can only pay approved settlements", settlementID, settlement.Status)
	}

	if err := s.repo.MarkPaid(ctx, settlementID); err != nil {
		return fmt.Errorf("marking settlement paid: %w", err)
	}

	// Update merchant receivables: increase total_settled_amount
	if err := s.repo.UpdateSettledAmount(ctx, settlement.MerchantID, settlement.NetAmount); err != nil {
		slog.Error("settlement marked paid but receivable update failed",
			"settlement_id", settlementID,
			"merchant_id", settlement.MerchantID,
			"net_amount", settlement.NetAmount,
			"error", err.Error())
	}

	slog.Info("settlement paid",
		"settlement_id", settlementID,
		"merchant_id", settlement.MerchantID,
		"net_amount", settlement.NetAmount)

	return nil
}

// GetByID returns a settlement by ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*Settlement, error) {
	return s.repo.GetByID(ctx, id)
}

// ListByMerchant returns settlements for a merchant.
func (s *Service) ListByMerchant(ctx context.Context, merchantID int64, status string) ([]Settlement, error) {
	return s.repo.ListByMerchant(ctx, merchantID, status)
}

// ListByStatus returns all settlements with a given status (admin queue).
func (s *Service) ListByStatus(ctx context.Context, status string) ([]Settlement, error) {
	if status == "" {
		status = StatusPending
	}
	return s.repo.ListByStatus(ctx, status)
}

// GetMerchantSummary returns settlement summary for a merchant.
func (s *Service) GetMerchantSummary(ctx context.Context, merchantID int64) (*SettlementSummary, error) {
	return s.repo.GetMerchantSummary(ctx, merchantID)
}

// RunDailySettlement calculates settlements for all merchants with outstanding synced amounts.
// Called by the job scheduler with configurable cutoff time.
func (s *Service) RunDailySettlement(ctx context.Context, cutoffTime time.Time, feeRateBps int64) ([]Settlement, error) {
	periodStart := cutoffTime.Add(-24 * time.Hour)
	periodEnd := cutoffTime

	slog.Info("running daily settlement",
		"period_start", periodStart.Format(time.RFC3339),
		"period_end", periodEnd.Format(time.RFC3339),
		"fee_rate_bps", feeRateBps)

	// Get all merchants with pending receivables
	merchants, err := s.repo.GetMerchantsWithReceivables(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting merchants with receivables: %w", err)
	}

	var settlements []Settlement
	for _, merchantID := range merchants {
		settlement, err := s.CalculateSettlement(ctx, CalculateSettlementRequest{
			MerchantID:  merchantID,
			PeriodStart: periodStart,
			PeriodEnd:   periodEnd,
			FeeRateBps:  feeRateBps,
		})
		if err != nil {
			// Skip merchants with no synced txns in this period
			slog.Debug("skipping merchant for settlement",
				"merchant_id", merchantID,
				"reason", err.Error())
			continue
		}
		settlements = append(settlements, *settlement)
	}

	slog.Info("daily settlement complete",
		"settlements_created", len(settlements),
		"merchants_checked", len(merchants))

	return settlements, nil
}

// --- Bank Settlement File Methods ---

// GenerateBankFile creates a CSV settlement file from all APPROVED settlements
// that haven't been assigned to a file yet. Returns the file record and CSV content.
func (s *Service) GenerateBankFile(ctx context.Context) (*SettlementFile, []byte, error) {
	records, err := s.repo.GetApprovedSettlementsForFile(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("getting approved settlements: %w", err)
	}
	if len(records) == 0 {
		return nil, nil, fmt.Errorf("no approved settlements pending file generation")
	}

	// Generate CSV content
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	// Header row
	if err := w.Write([]string{
		"settlement_id", "merchant_id", "merchant_name", "bank",
		"period_start", "period_end",
		"total_amount_paisa", "fee_amount_paisa", "net_amount_paisa",
	}); err != nil {
		return nil, nil, fmt.Errorf("writing CSV header: %w", err)
	}

	var totalAmount, totalFees, totalNet int64
	for _, r := range records {
		totalAmount += r.TotalAmount
		totalFees += r.FeeAmount
		totalNet += r.NetAmount

		if err := w.Write([]string{
			strconv.FormatInt(r.SettlementID, 10),
			strconv.FormatInt(r.MerchantID, 10),
			r.MerchantName,
			r.SettlementBank,
			r.PeriodStart,
			r.PeriodEnd,
			strconv.FormatInt(r.TotalAmount, 10),
			strconv.FormatInt(r.FeeAmount, 10),
			strconv.FormatInt(r.NetAmount, 10),
		}); err != nil {
			return nil, nil, fmt.Errorf("writing CSV record: %w", err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, nil, fmt.Errorf("flushing CSV: %w", err)
	}

	// Create file record
	filename := fmt.Sprintf("settlement_%s.csv", time.Now().UTC().Format("20060102_150405"))
	file := &SettlementFile{
		Filename:     filename,
		FileFormat:   "csv",
		TotalRecords: len(records),
		TotalAmount:  totalAmount,
		TotalFees:    totalFees,
		TotalNet:     totalNet,
		Status:       FileStatusGenerated,
	}
	if err := s.repo.CreateSettlementFile(ctx, file); err != nil {
		return nil, nil, fmt.Errorf("creating settlement file record: %w", err)
	}

	// Link each settlement to this file
	for _, r := range records {
		if err := s.repo.LinkSettlementToFile(ctx, r.SettlementID, file.ID); err != nil {
			slog.Error("linking settlement to file",
				"settlement_id", r.SettlementID,
				"file_id", file.ID,
				"error", err.Error())
		}
	}

	slog.Info("bank settlement file generated",
		"file_id", file.ID,
		"filename", filename,
		"records", len(records),
		"total_net_paisa", totalNet)

	return file, buf.Bytes(), nil
}

// MarkFileSent marks a settlement file as sent to the bank.
func (s *Service) MarkFileSent(ctx context.Context, fileID int64) error {
	if err := s.repo.MarkFileSent(ctx, fileID); err != nil {
		return fmt.Errorf("marking file sent: %w", err)
	}
	slog.Info("settlement file marked as sent", "file_id", fileID)
	return nil
}

// ConfirmBankPayment handles bank confirmation: marks file as confirmed and
// transitions all linked settlements to PAID.
func (s *Service) ConfirmBankPayment(ctx context.Context, fileID int64, req ConfirmBankPaymentRequest) error {
	if req.BankReference == "" {
		return fmt.Errorf("bank_reference is required")
	}

	file, err := s.repo.GetSettlementFile(ctx, fileID)
	if err != nil {
		return fmt.Errorf("settlement file not found: %w", err)
	}
	if file.Status != FileStatusSent {
		return fmt.Errorf("file %d is %s, can only confirm sent files", fileID, file.Status)
	}

	// Confirm the file
	if err := s.repo.ConfirmFile(ctx, fileID); err != nil {
		return fmt.Errorf("confirming file: %w", err)
	}

	// Get all settlements linked to this file and mark them paid
	settlements, err := s.repo.ListByFileID(ctx, fileID)
	if err != nil {
		return fmt.Errorf("listing settlements for file %d: %w", fileID, err)
	}
	if len(settlements) == 0 {
		return fmt.Errorf("no settlements linked to file %d", fileID)
	}
	for _, settlement := range settlements {
		if settlement.Status != StatusApproved {
			slog.Warn("skipping non-approved settlement in file confirmation",
				"settlement_id", settlement.ID, "status", settlement.Status)
			continue
		}
		if err := s.repo.SetBankReference(ctx, settlement.ID, req.BankReference); err != nil {
			slog.Error("setting bank reference", "settlement_id", settlement.ID, "error", err.Error())
			continue
		}
		if err := s.MarkSettlementPaid(ctx, settlement.ID); err != nil {
			slog.Error("marking settlement paid from bank confirmation",
				"settlement_id", settlement.ID, "error", err.Error())
		}
	}

	slog.Info("bank payment confirmed",
		"file_id", fileID,
		"bank_reference", req.BankReference)
	return nil
}

// MarkSettlementFailed transitions a settlement from approved to failed.
func (s *Service) MarkSettlementFailed(ctx context.Context, id int64, req MarkSettlementFailedRequest) error {
	if req.Reason == "" {
		return fmt.Errorf("failure reason is required")
	}
	if err := s.repo.MarkFailed(ctx, id, req.Reason); err != nil {
		return fmt.Errorf("marking settlement failed: %w", err)
	}
	slog.Warn("settlement marked as failed", "settlement_id", id, "reason", req.Reason)
	return nil
}

// GetSettlementFile returns a settlement file by ID.
func (s *Service) GetSettlementFile(ctx context.Context, id int64) (*SettlementFile, error) {
	return s.repo.GetSettlementFile(ctx, id)
}

// ListSettlementFiles returns settlement files with optional status filter.
func (s *Service) ListSettlementFiles(ctx context.Context, status string) ([]SettlementFile, error) {
	return s.repo.ListSettlementFiles(ctx, status)
}
