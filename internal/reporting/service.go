package reporting

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/doqett/go-payment/internal/float"
)

// Service generates NRB reports, transaction analytics, and agent alerts.
type Service struct {
	repo     *Repository
	floatSvc *float.Service
}

func NewService(repo *Repository, floatSvc *float.Service) *Service {
	return &Service{repo: repo, floatSvc: floatSvc}
}

// GenerateDailySummary generates a daily NRB report for the given date.
func (s *Service) GenerateDailySummary(ctx context.Context, date time.Time) (*NRBReport, error) {
	dayStart := date.Truncate(24 * time.Hour)
	dayEnd := dayStart.Add(24 * time.Hour)

	// Transaction stats
	stats, err := s.repo.GetTransactionStats(ctx, dayStart, dayEnd)
	if err != nil {
		return nil, fmt.Errorf("getting transaction stats: %w", err)
	}

	// Entity counts
	activeCards, err := s.repo.GetActiveCardCount(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting active card count: %w", err)
	}
	activeMerchants, err := s.repo.GetActiveMerchantCount(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting active merchant count: %w", err)
	}
	activeTerminals, err := s.repo.GetActiveTerminalCount(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting active terminal count: %w", err)
	}
	newCards, err := s.repo.GetNewCardCount(ctx, dayStart, dayEnd)
	if err != nil {
		return nil, fmt.Errorf("getting new card count: %w", err)
	}

	// Float position
	invariant, err := s.floatSvc.CheckInvariant(ctx)
	if err != nil {
		return nil, fmt.Errorf("checking float invariant: %w", err)
	}

	// Build summary
	summary := DailySummary{
		Date:              dayStart.Format(time.DateOnly),
		TotalTransactions: stats.TotalCount,
		TotalValue:        stats.TotalValue,
		ActiveCards:       activeCards,
		ActiveMerchants:   activeMerchants,
		ActiveTerminals:   activeTerminals,
		NewCards:          newCards,
		FloatPosition: FloatPositionData{
			SystemReserve:    invariant.SystemReserve,
			EscrowBalance:    invariant.EscrowBalance,
			ClearingBalance:  invariant.ClearingBalance,
			TotalCardBalance: invariant.TotalCardBalance,
			Difference:       invariant.Difference,
		},
	}

	// Extract debit/credit breakdowns
	for _, tb := range stats.ByType {
		switch tb.Type {
		case "debit":
			summary.DebitCount = tb.Count
			summary.DebitValue = tb.Value
		case "credit":
			summary.CreditCount = tb.Count
			summary.CreditValue = tb.Value
		}
	}

	dataJSON, err := json.Marshal(summary)
	if err != nil {
		return nil, fmt.Errorf("marshaling daily summary: %w", err)
	}

	report := &NRBReport{
		ReportType:  ReportTypeDaily,
		PeriodStart: dayStart,
		PeriodEnd:   dayEnd,
		DataJSON:    string(dataJSON),
	}

	if err := s.repo.SaveReport(ctx, report); err != nil {
		return nil, fmt.Errorf("saving daily report: %w", err)
	}

	slog.Info("daily NRB report generated",
		"report_id", report.ID,
		"date", summary.Date,
		"txn_count", summary.TotalTransactions,
		"txn_value", summary.TotalValue)

	return report, nil
}

// GenerateFloatPositionReport generates a float position report.
func (s *Service) GenerateFloatPositionReport(ctx context.Context) (*NRBReport, error) {
	invariant, err := s.floatSvc.CheckInvariant(ctx)
	if err != nil {
		return nil, fmt.Errorf("checking float invariant: %w", err)
	}

	now := time.Now().UTC()
	fpData := FloatPositionData{
		SystemReserve:    invariant.SystemReserve,
		EscrowBalance:    invariant.EscrowBalance,
		ClearingBalance:  invariant.ClearingBalance,
		TotalCardBalance: invariant.TotalCardBalance,
		Difference:       invariant.Difference,
	}

	dataJSON, err := json.Marshal(fpData)
	if err != nil {
		return nil, fmt.Errorf("marshaling float position: %w", err)
	}

	report := &NRBReport{
		ReportType:  ReportTypeFloat,
		PeriodStart: now.Truncate(24 * time.Hour),
		PeriodEnd:   now,
		DataJSON:    string(dataJSON),
	}

	if err := s.repo.SaveReport(ctx, report); err != nil {
		return nil, fmt.Errorf("saving float position report: %w", err)
	}

	slog.Info("float position report generated", "report_id", report.ID)
	return report, nil
}

// GetTransactionAnalytics returns comprehensive analytics for a date range.
func (s *Service) GetTransactionAnalytics(ctx context.Context, filter AnalyticsFilter) (*TransactionAnalytics, error) {
	if filter.PeriodEnd.Before(filter.PeriodStart) {
		return nil, fmt.Errorf("period_end must be after period_start")
	}

	stats, err := s.repo.GetTransactionStats(ctx, filter.PeriodStart, filter.PeriodEnd)
	if err != nil {
		return nil, fmt.Errorf("getting transaction stats: %w", err)
	}

	// Merchant breakdown
	merchants, err := s.repo.GetMerchantBreakdown(ctx, filter.PeriodStart, filter.PeriodEnd)
	if err != nil {
		return nil, fmt.Errorf("getting merchant breakdown: %w", err)
	}
	stats.ByMerchant = merchants

	// Card type breakdown
	cardTypes, err := s.repo.GetCardTypeBreakdown(ctx, filter.PeriodStart, filter.PeriodEnd)
	if err != nil {
		return nil, fmt.Errorf("getting card type breakdown: %w", err)
	}
	stats.ByCardType = cardTypes

	return stats, nil
}

// CheckAgentAlerts checks all active agents for low balance and clearing delays.
func (s *Service) CheckAgentAlerts(ctx context.Context, lowBalanceThreshold int64) ([]AgentAlert, error) {
	var alerts []AgentAlert

	// Low balance check
	balances, err := s.repo.GetAgentBalances(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting agent balances: %w", err)
	}
	for _, ab := range balances {
		if ab.Balance < lowBalanceThreshold {
			alerts = append(alerts, AgentAlert{
				AgentID:      ab.AgentID,
				AgentName:    ab.AgentName,
				AlertType:    AlertLowBalance,
				Message:      fmt.Sprintf("Agent %s balance %d paisa below threshold %d paisa", ab.AgentName, ab.Balance, lowBalanceThreshold),
				CurrentValue: ab.Balance,
				Threshold:    lowBalanceThreshold,
			})
		}
	}

	// Clearing delay check (>48h)
	clearingAge, err := s.repo.GetClearingAge(ctx)
	if err != nil {
		slog.Warn("failed to check clearing age", "error", err)
	} else if clearingAge > 48*time.Hour {
		alerts = append(alerts, AgentAlert{
			AlertType:    AlertClearingDelay,
			Message:      fmt.Sprintf("Oldest clearing entry is %.0f hours old (threshold: 48h)", clearingAge.Hours()),
			CurrentValue: int64(clearingAge.Hours()),
			Threshold:    48,
		})
	}

	if len(alerts) > 0 {
		slog.Warn("agent alerts generated", "alert_count", len(alerts))
	}

	return alerts, nil
}

// GetReport returns a report by ID.
func (s *Service) GetReport(ctx context.Context, id int64) (*NRBReport, error) {
	return s.repo.GetReport(ctx, id)
}

// ListReports returns reports filtered by type.
func (s *Service) ListReports(ctx context.Context, reportType string, limit int) ([]NRBReport, error) {
	return s.repo.ListReports(ctx, reportType, limit)
}

// MarkReportSubmitted marks a report as submitted to NRB.
func (s *Service) MarkReportSubmitted(ctx context.Context, id int64) error {
	return s.repo.MarkSubmitted(ctx, id)
}
