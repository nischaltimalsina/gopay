package card

import (
	"context"
	"fmt"
	"log/slog"

	agentpkg "github.com/doqett/go-payment/internal/agent"
	floatpkg "github.com/doqett/go-payment/internal/float"
)

type Service struct {
	repo      *Repository
	agentSvc  *agentpkg.Service
	floatSvc  *floatpkg.Service
	floatRepo *floatpkg.Repository
}

func NewService(repo *Repository, agentSvc *agentpkg.Service, floatSvc *floatpkg.Service, floatRepo *floatpkg.Repository) *Service {
	return &Service{
		repo:      repo,
		agentSvc:  agentSvc,
		floatSvc:  floatSvc,
		floatRepo: floatRepo,
	}
}

func (s *Service) GetByUID(ctx context.Context, uid string) (*Card, error) {
	return s.repo.GetByUID(ctx, uid)
}

func (s *Service) List(ctx context.Context, filter ListCardsFilter) ([]Card, error) {
	return s.repo.List(ctx, filter)
}

func (s *Service) ListCardTypes(ctx context.Context) ([]CardType, error) {
	return s.repo.ListCardTypes(ctx)
}

func (s *Service) UpdateStatus(ctx context.Context, uid string, status string) error {
	return s.repo.UpdateStatus(ctx, uid, status)
}

// TopUpCard processes a card top-up: debits agent float, credits system_reserve, updates card balance.
// Flow: validate agent -> validate card -> check balance sufficiency -> check max_balance limit
//       -> post ledger entry -> update card balance_snapshot
func (s *Service) TopUpCard(ctx context.Context, req TopUpRequest) (*TopUpResponse, error) {
	if req.Amount <= 0 {
		return nil, fmt.Errorf("amount must be positive, got %d", req.Amount)
	}
	if req.CardUID == "" {
		return nil, fmt.Errorf("card_uid is required")
	}
	if req.IdempotencyKey == "" {
		return nil, fmt.Errorf("idempotency_key is required")
	}

	// 1. Look up agent and verify active
	agent, err := s.agentSvc.GetByID(ctx, req.AgentID)
	if err != nil {
		return nil, fmt.Errorf("agent not found: %w", err)
	}
	if agent.Status != "active" {
		return nil, fmt.Errorf("agent %d is %s, cannot top up", agent.ID, agent.Status)
	}
	if agent.FloatAccountID == nil {
		return nil, fmt.Errorf("agent %d has no float account", agent.ID)
	}

	// 2. Look up card and verify active
	card, err := s.repo.GetByUID(ctx, req.CardUID)
	if err != nil {
		return nil, fmt.Errorf("card not found: %w", err)
	}
	if card.Status != StatusActive {
		return nil, fmt.Errorf("card %s is %s, cannot top up", card.UID, card.Status)
	}

	// 3. Check max_balance limit for the card type
	cardType, err := s.repo.GetCardType(ctx, card.CardTypeID)
	if err != nil {
		return nil, fmt.Errorf("getting card type: %w", err)
	}
	if card.BalanceSnapshot+req.Amount > cardType.MaxBalance {
		return nil, fmt.Errorf("top-up would exceed max balance: current %d + %d > max %d",
			card.BalanceSnapshot, req.Amount, cardType.MaxBalance)
	}

	// 4. Check agent has sufficient float
	agentAccount, err := s.floatRepo.GetAccount(ctx, *agent.FloatAccountID)
	if err != nil {
		return nil, fmt.Errorf("getting agent float account: %w", err)
	}
	if agentAccount.Balance < req.Amount {
		return nil, fmt.Errorf("insufficient agent float: available %d, required %d",
			agentAccount.Balance, req.Amount)
	}

	// 5. Get system_reserve account
	sysReserve, err := s.floatRepo.GetAccountByEntityType(ctx, "system_reserve")
	if err != nil {
		return nil, fmt.Errorf("getting system_reserve account: %w", err)
	}

	// 6-7. Atomically post ledger entry and update card balance in a single transaction
	tx, err := s.floatRepo.BeginSerializableTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning top-up transaction: %w", err)
	}
	defer tx.Rollback()

	entry, err := s.floatRepo.PostEntryTx(ctx, tx, floatpkg.PostEntryRequest{
		DebitAccountID:  *agent.FloatAccountID,
		CreditAccountID: sysReserve.ID,
		Amount:          req.Amount,
		EntryType:       "topup",
		Reference:       fmt.Sprintf("topup:card=%s:agent=%d", req.CardUID, req.AgentID),
		IdempotencyKey:  req.IdempotencyKey,
	})
	if err != nil {
		return nil, fmt.Errorf("posting top-up ledger entry: %w", err)
	}

	previousBalance := card.BalanceSnapshot
	newBalance, err := s.repo.UpdateBalanceSnapshotTx(ctx, tx, req.CardUID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("updating card balance: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("committing top-up transaction: %w", err)
	}

	slog.Info("card topped up",
		"card_uid", req.CardUID,
		"agent_id", req.AgentID,
		"amount", req.Amount,
		"previous_balance", previousBalance,
		"new_balance", newBalance,
		"ledger_entry_id", entry.ID)

	return &TopUpResponse{
		CardUID:         req.CardUID,
		PreviousBalance: previousBalance,
		NewBalance:      newBalance,
		Amount:          req.Amount,
		LedgerEntryID:   entry.ID,
	}, nil
}
