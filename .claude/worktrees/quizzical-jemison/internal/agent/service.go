package agent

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

func (s *Service) Create(ctx context.Context, req CreateAgentRequest) (*Agent, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("agent name is required")
	}

	floatAccount := &floatpkg.FloatAccount{
		EntityType: "agent",
		Label:      "Agent: " + req.Name,
		Balance:    0,
		Currency:   "NPR",
	}
	if err := s.floatRepo.CreateAccount(ctx, floatAccount); err != nil {
		return nil, fmt.Errorf("creating agent float account: %w", err)
	}

	agent := &Agent{
		Name:           req.Name,
		Location:       req.Location,
		Status:         "active",
		FloatAccountID: &floatAccount.ID,
	}
	if err := s.repo.Create(ctx, agent); err != nil {
		return nil, fmt.Errorf("creating agent: %w", err)
	}

	slog.Info("agent created", "id", agent.ID, "name", agent.Name, "float_account_id", floatAccount.ID)
	return agent, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Agent, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, status string) ([]Agent, error) {
	return s.repo.List(ctx, status)
}

func (s *Service) Update(ctx context.Context, id int64, req UpdateAgentRequest) (*Agent, error) {
	if req.Status != nil {
		switch *req.Status {
		case "active", "suspended", "inactive":
		default:
			return nil, fmt.Errorf("invalid status: %s", *req.Status)
		}
	}
	return s.repo.Update(ctx, id, req)
}
