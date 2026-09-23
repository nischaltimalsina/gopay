package float

import (
	"context"
	"fmt"
	"log/slog"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) PostEntry(ctx context.Context, req PostEntryRequest) (*LedgerEntry, error) {
	if req.Amount <= 0 {
		return nil, fmt.Errorf("amount must be positive, got %d", req.Amount)
	}
	if req.DebitAccountID == req.CreditAccountID {
		return nil, fmt.Errorf("debit and credit accounts must differ")
	}
	if req.IdempotencyKey == "" {
		return nil, fmt.Errorf("idempotency key is required")
	}

	entry, err := s.repo.PostEntry(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("posting ledger entry: %w", err)
	}

	slog.Info("ledger entry posted",
		"entry_id", entry.ID,
		"debit", entry.DebitAccountID,
		"credit", entry.CreditAccountID,
		"amount", entry.Amount,
		"type", entry.EntryType,
	)

	return entry, nil
}

func (s *Service) GetAccount(ctx context.Context, id int64) (*FloatAccount, error) {
	return s.repo.GetAccount(ctx, id)
}

func (s *Service) ListAccounts(ctx context.Context) ([]FloatAccount, error) {
	return s.repo.ListAccounts(ctx)
}

func (s *Service) ListEntries(ctx context.Context, limit, offset int) ([]LedgerEntry, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	return s.repo.ListEntries(ctx, limit, offset)
}

func (s *Service) CheckInvariant(ctx context.Context) (*InvariantResult, error) {
	return s.CheckInvariantWithThreshold(ctx, 0)
}

// CheckInvariantWithThreshold checks the float invariant with a configurable alert threshold (in paisa).
func (s *Service) CheckInvariantWithThreshold(ctx context.Context, alertThreshold int64) (*InvariantResult, error) {
	result, err := s.repo.CheckInvariant(ctx, alertThreshold)
	if err != nil {
		return nil, fmt.Errorf("checking float invariant: %w", err)
	}

	if result.Status != "ok" {
		slog.Warn("float invariant check",
			"status", result.Status,
			"difference", result.Difference,
			"card_total", result.TotalCardBalance,
			"system_reserve", result.SystemReserve,
		)
	}

	return result, nil
}
