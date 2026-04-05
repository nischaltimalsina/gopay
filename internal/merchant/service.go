package merchant

import (
	"context"
	"fmt"
	"log/slog"

	floatpkg "github.com/doqett/go-payment/internal/float"
)

type Service struct {
	repo      *Repository
	floatRepo *floatpkg.Repository
}

func NewService(repo *Repository, floatRepo *floatpkg.Repository) *Service {
	return &Service{repo: repo, floatRepo: floatRepo}
}

func (s *Service) Create(ctx context.Context, req CreateMerchantRequest) (*Merchant, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("merchant name is required")
	}

	// Create float account for merchant
	floatAccount := &floatpkg.FloatAccount{
		EntityType: "merchant",
		Label:      "Merchant: " + req.Name,
		Balance:    0,
		Currency:   "NPR",
	}
	if err := s.floatRepo.CreateAccount(ctx, floatAccount); err != nil {
		return nil, fmt.Errorf("creating merchant float account: %w", err)
	}

	m := &Merchant{
		Name:           req.Name,
		Category:       req.Category,
		Location:       req.Location,
		Status:         "active",
		SettlementBank: req.SettlementBank,
		FloatAccountID: &floatAccount.ID,
	}
	if req.Category == "" {
		m.Category = "retail"
	}

	if err := s.repo.Create(ctx, m); err != nil {
		return nil, fmt.Errorf("creating merchant: %w", err)
	}

	slog.Info("merchant created", "id", m.ID, "name", m.Name, "float_account_id", floatAccount.ID)
	return m, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Merchant, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, status string) ([]Merchant, error) {
	return s.repo.List(ctx, status)
}

func (s *Service) Update(ctx context.Context, id int64, req UpdateMerchantRequest) (*Merchant, error) {
	if req.Status != nil {
		switch *req.Status {
		case "active", "suspended", "inactive":
		default:
			return nil, fmt.Errorf("invalid status: %s", *req.Status)
		}
	}
	return s.repo.Update(ctx, id, req)
}
