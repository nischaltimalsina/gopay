package fraud

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// RunAllChecks runs all fraud detection rules with configurable thresholds and creates alerts for violations.
// Returns total new alerts created.
func (s *Service) RunAllChecks(ctx context.Context, counterGapThreshold int64, silentDaysThreshold int, velocityWindowMin int, velocityTxnThreshold int64, velocityAmtThreshold int64) (int, error) {
	var total int

	if counterGapThreshold <= 0 {
		counterGapThreshold = DefaultCounterGapThreshold
	}
	n, err := s.RunCounterGapDetection(ctx, counterGapThreshold)
	if err != nil {
		slog.Error("counter gap detection failed", "error", err.Error())
	} else {
		total += n
	}

	if silentDaysThreshold <= 0 {
		silentDaysThreshold = DefaultSilentDaysThreshold
	}
	n, err = s.RunSyncAnomalyDetection(ctx, silentDaysThreshold)
	if err != nil {
		slog.Error("sync anomaly detection failed", "error", err.Error())
	} else {
		total += n
	}

	if velocityWindowMin <= 0 {
		velocityWindowMin = DefaultVelocityWindowMinutes
	}
	if velocityTxnThreshold <= 0 {
		velocityTxnThreshold = DefaultVelocityTxnThreshold
	}
	if velocityAmtThreshold <= 0 {
		velocityAmtThreshold = DefaultVelocityAmtThreshold
	}
	n, err = s.RunVelocityCheck(ctx, velocityWindowMin, velocityTxnThreshold, velocityAmtThreshold)
	if err != nil {
		slog.Error("velocity check failed", "error", err.Error())
	} else {
		total += n
	}

	slog.Info("fraud detection complete", "new_alerts", total)
	return total, nil
}

// RunCounterGapDetection detects cards where card_counter jumps by >= threshold.
// A gap of 5+ means transactions happened offline and were never synced, which could
// indicate a cloned card, replay attack, or lost POS data.
func (s *Service) RunCounterGapDetection(ctx context.Context, threshold int64) (int, error) {
	gaps, err := s.repo.FindCounterGaps(ctx, threshold)
	if err != nil {
		return 0, fmt.Errorf("finding counter gaps: %w", err)
	}

	created := 0
	for _, gap := range gaps {
		cardUID := gap.CardUID
		// Dedup: skip if a recent alert exists for this card+type
		exists, err := s.repo.ExistsRecent(ctx, TypeCounterGap, &cardUID, nil, 24*time.Hour)
		if err != nil {
			slog.Warn("dedup check failed", "card_uid", cardUID, "error", err.Error())
			continue
		}
		if exists {
			continue
		}

		severity := SeverityMedium
		if gap.GapSize >= 20 {
			severity = SeverityCritical
		} else if gap.GapSize >= 10 {
			severity = SeverityHigh
		}

		detail := CounterGapDetail{
			ExpectedCounter: gap.ExpectedCounter,
			ActualCounter:   gap.ActualCounter,
			GapSize:         gap.GapSize,
			LastTxnID:       gap.LastTxnID,
		}
		detailJSON, _ := json.Marshal(detail)

		terminalID := gap.TerminalID
		alert := &FraudAlert{
			AlertType:  TypeCounterGap,
			Severity:   severity,
			CardUID:    &cardUID,
			TerminalID: &terminalID,
			Details:    string(detailJSON),
			Status:     StatusOpen,
		}

		if err := s.repo.Create(ctx, alert); err != nil {
			slog.Error("creating counter gap alert", "card_uid", cardUID, "error", err.Error())
			continue
		}

		slog.Warn("fraud alert: counter gap detected",
			"alert_id", alert.ID,
			"card_uid", cardUID,
			"gap_size", gap.GapSize,
			"severity", severity)
		created++
	}

	return created, nil
}

// RunSyncAnomalyDetection detects active terminals that haven't synced in silentDays.
// A terminal that synced daily but goes silent for 14+ days may indicate compromise,
// device theft, or intentional float manipulation.
func (s *Service) RunSyncAnomalyDetection(ctx context.Context, silentDays int) (int, error) {
	terminals, err := s.repo.FindSilentTerminals(ctx, silentDays)
	if err != nil {
		return 0, fmt.Errorf("finding silent terminals: %w", err)
	}

	created := 0
	for _, t := range terminals {
		terminalID := t.TerminalID
		// Dedup: skip if recent alert exists for this terminal+type
		exists, err := s.repo.ExistsRecent(ctx, TypeSyncAnomaly, nil, &terminalID, 7*24*time.Hour)
		if err != nil {
			slog.Warn("dedup check failed", "terminal_id", terminalID, "error", err.Error())
			continue
		}
		if exists {
			continue
		}

		severity := SeverityMedium
		if t.DaysSilent >= 30 {
			severity = SeverityHigh
		}

		detail := SyncAnomalyDetail{
			LastSyncAt: t.LastSyncAt,
			DaysSilent: t.DaysSilent,
			DeviceID:   t.DeviceID,
		}
		detailJSON, _ := json.Marshal(detail)

		merchantID := t.MerchantID
		alert := &FraudAlert{
			AlertType:  TypeSyncAnomaly,
			Severity:   severity,
			TerminalID: &terminalID,
			MerchantID: &merchantID,
			Details:    string(detailJSON),
			Status:     StatusOpen,
		}

		if err := s.repo.Create(ctx, alert); err != nil {
			slog.Error("creating sync anomaly alert", "terminal_id", terminalID, "error", err.Error())
			continue
		}

		slog.Warn("fraud alert: sync anomaly detected",
			"alert_id", alert.ID,
			"terminal_id", terminalID,
			"days_silent", t.DaysSilent,
			"severity", severity)
		created++
	}

	return created, nil
}

// RunVelocityCheck detects cards with too many transactions or too high amounts in a window.
// High velocity may indicate automated fraud, cloned cards, or compromised POS.
func (s *Service) RunVelocityCheck(ctx context.Context, windowMinutes int, txnThreshold, amtThreshold int64) (int, error) {
	violations, err := s.repo.FindVelocityViolations(ctx, windowMinutes, txnThreshold, amtThreshold)
	if err != nil {
		return 0, fmt.Errorf("finding velocity violations: %w", err)
	}

	created := 0
	for _, v := range violations {
		cardUID := v.CardUID
		// Dedup
		exists, err := s.repo.ExistsRecent(ctx, TypeVelocity, &cardUID, nil, time.Duration(windowMinutes)*time.Minute)
		if err != nil {
			slog.Warn("dedup check failed", "card_uid", cardUID, "error", err.Error())
			continue
		}
		if exists {
			continue
		}

		severity := SeverityHigh
		if v.TxnCount > 50 || v.TotalAmount > 1000000 {
			severity = SeverityCritical
		}

		detail := VelocityDetail{
			TxnCount:      v.TxnCount,
			WindowMinutes: windowMinutes,
			TotalAmount:   v.TotalAmount,
			Threshold:     txnThreshold,
		}
		detailJSON, _ := json.Marshal(detail)

		terminalID := v.TerminalID
		alert := &FraudAlert{
			AlertType:  TypeVelocity,
			Severity:   severity,
			CardUID:    &cardUID,
			TerminalID: &terminalID,
			Details:    string(detailJSON),
			Status:     StatusOpen,
		}

		if err := s.repo.Create(ctx, alert); err != nil {
			slog.Error("creating velocity alert", "card_uid", cardUID, "error", err.Error())
			continue
		}

		slog.Warn("fraud alert: velocity violation detected",
			"alert_id", alert.ID,
			"card_uid", cardUID,
			"txn_count", v.TxnCount,
			"total_amount", v.TotalAmount,
			"severity", severity)
		created++
	}

	return created, nil
}

// CreateAlert creates a manual fraud alert (e.g., from MAC mismatch during sync).
func (s *Service) CreateAlert(ctx context.Context, req CreateAlertRequest) (*FraudAlert, error) {
	if req.AlertType == "" {
		return nil, fmt.Errorf("alert_type is required")
	}
	if req.Severity == "" {
		req.Severity = SeverityMedium
	}

	alert := &FraudAlert{
		AlertType:  req.AlertType,
		Severity:   req.Severity,
		CardUID:    req.CardUID,
		TerminalID: req.TerminalID,
		MerchantID: req.MerchantID,
		Details:    req.Details,
		Status:     StatusOpen,
	}
	if alert.Details == "" {
		alert.Details = "{}"
	}

	if err := s.repo.Create(ctx, alert); err != nil {
		return nil, fmt.Errorf("creating fraud alert: %w", err)
	}

	slog.Warn("manual fraud alert created",
		"alert_id", alert.ID,
		"type", req.AlertType,
		"severity", req.Severity)
	return alert, nil
}

// ResolveAlert resolves or marks an alert as false positive.
func (s *Service) ResolveAlert(ctx context.Context, id int64, req ResolveAlertRequest) error {
	if req.Status != StatusResolved && req.Status != StatusFalsePositive {
		return fmt.Errorf("status must be 'resolved' or 'false_positive'")
	}
	if req.ResolvedBy == "" {
		return fmt.Errorf("resolved_by is required")
	}

	alert, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("alert not found: %w", err)
	}
	if alert.Status == StatusResolved || alert.Status == StatusFalsePositive {
		return fmt.Errorf("alert %d is already %s", id, alert.Status)
	}

	if err := s.repo.UpdateStatus(ctx, id, req.Status, req.ResolvedBy, req.ResolutionNote); err != nil {
		return fmt.Errorf("resolving alert: %w", err)
	}

	slog.Info("fraud alert resolved",
		"alert_id", id,
		"status", req.Status,
		"resolved_by", req.ResolvedBy)
	return nil
}

// InvestigateAlert transitions an alert to investigating status.
func (s *Service) InvestigateAlert(ctx context.Context, id int64) error {
	alert, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("alert not found: %w", err)
	}
	if alert.Status != StatusOpen {
		return fmt.Errorf("alert %d is %s, can only investigate open alerts", id, alert.Status)
	}

	if err := s.repo.UpdateStatus(ctx, id, StatusInvestigating, "", ""); err != nil {
		return fmt.Errorf("updating alert status: %w", err)
	}

	slog.Info("fraud alert under investigation", "alert_id", id)
	return nil
}

// GetByID returns a fraud alert by ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*FraudAlert, error) {
	return s.repo.GetByID(ctx, id)
}

// ListAlerts returns fraud alerts matching the filter.
func (s *Service) ListAlerts(ctx context.Context, f AlertFilter) ([]FraudAlert, error) {
	return s.repo.List(ctx, f)
}

// GetAlertCounts returns counts by status.
func (s *Service) GetAlertCounts(ctx context.Context) (*AlertCounts, error) {
	return s.repo.CountByStatus(ctx)
}
