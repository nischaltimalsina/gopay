package compliance

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/doqett/go-payment/internal/float"
)

type Service struct {
	repo            *Repository
	floatSvc        *float.Service
	alertThreshold  int64 // paisa; 0 = default (100)
}

func NewService(repo *Repository, floatSvc *float.Service) *Service {
	return &Service{repo: repo, floatSvc: floatSvc}
}

// SetAlertThreshold configures the float invariant alert threshold (in paisa).
func (s *Service) SetAlertThreshold(threshold int64) {
	s.alertThreshold = threshold
}

// RunInvariantCheck runs the float invariant check and stores the result as a compliance snapshot.
// Should be called daily (after settlement) or on-demand from admin.
func (s *Service) RunInvariantCheck(ctx context.Context) (*Snapshot, error) {
	result, err := s.floatSvc.CheckInvariantWithThreshold(ctx, s.alertThreshold)
	if err != nil {
		return nil, fmt.Errorf("running float invariant check: %w", err)
	}

	snapshot := &Snapshot{
		SnapshotDate:     time.Now().UTC().Truncate(24 * time.Hour),
		TotalCardBalance: result.TotalCardBalance,
		SystemReserve:    result.SystemReserve,
		EscrowBalance:    result.EscrowBalance,
		ClearingBalance:  result.ClearingBalance,
		Difference:       result.Difference,
		Status:           result.Status,
	}

	if err := s.repo.CreateSnapshot(ctx, snapshot); err != nil {
		return nil, fmt.Errorf("saving compliance snapshot: %w", err)
	}

	slog.Info("compliance snapshot created",
		"snapshot_id", snapshot.ID,
		"date", snapshot.SnapshotDate.Format(time.DateOnly),
		"status", snapshot.Status,
		"difference", snapshot.Difference,
		"card_total", snapshot.TotalCardBalance,
		"system_reserve", snapshot.SystemReserve)

	if snapshot.Status != StatusOK {
		slog.Warn("COMPLIANCE ALERT: float invariant mismatch",
			"status", snapshot.Status,
			"difference", snapshot.Difference)
	}

	return snapshot, nil
}

// GetLatest returns the most recent compliance snapshot.
func (s *Service) GetLatest(ctx context.Context) (*Snapshot, error) {
	return s.repo.GetLatest(ctx)
}

// ListRecent returns recent compliance snapshots.
func (s *Service) ListRecent(ctx context.Context, limit int) ([]Snapshot, error) {
	return s.repo.ListRecent(ctx, limit)
}

// ListByDateRange returns snapshots in a date range.
func (s *Service) ListByDateRange(ctx context.Context, from, to time.Time) ([]Snapshot, error) {
	return s.repo.ListByDateRange(ctx, from, to)
}

// GetAlertCounts returns counts of alert and critical snapshots (for dashboard).
func (s *Service) GetAlertCounts(ctx context.Context) (map[string]int64, error) {
	alertCount, err := s.repo.CountByStatus(ctx, StatusAlert)
	if err != nil {
		return nil, fmt.Errorf("counting alerts: %w", err)
	}
	criticalCount, err := s.repo.CountByStatus(ctx, StatusCritical)
	if err != nil {
		return nil, fmt.Errorf("counting criticals: %w", err)
	}
	return map[string]int64{
		"alert":    alertCount,
		"critical": criticalCount,
	}, nil
}
