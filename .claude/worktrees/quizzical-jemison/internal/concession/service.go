package concession

import (
	"context"
	"fmt"
	"log/slog"
)

// Service implements the concession rules engine.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// EvaluateDiscount is the core rules engine. Given a card type, merchant category,
// and original amount, it returns the applicable discount.
// Returns no-discount result if no matching rule exists.
func (s *Service) EvaluateDiscount(ctx context.Context, req EvaluateRequest) (*EvaluateResult, error) {
	if req.CardTypeID <= 0 {
		return nil, fmt.Errorf("card_type_id is required")
	}
	if req.MerchantCategory == "" {
		return nil, fmt.Errorf("merchant_category is required")
	}
	if req.OriginalAmount <= 0 {
		return nil, fmt.Errorf("original_amount must be positive")
	}

	rule, err := s.repo.FindRule(ctx, req.CardTypeID, req.MerchantCategory)
	if err != nil {
		return nil, fmt.Errorf("looking up concession rule: %w", err)
	}

	// No matching rule — no discount
	if rule == nil {
		return &EvaluateResult{
			DiscountType:   "",
			DiscountValue:  0,
			DiscountAmount: 0,
			FinalAmount:    req.OriginalAmount,
			Applied:        false,
		}, nil
	}

	// Calculate discount based on type
	var discountAmount int64
	switch rule.DiscountType {
	case DiscountPercentage:
		// discount_value is in basis points: 2000 = 20%
		discountAmount = (req.OriginalAmount * rule.DiscountValue) / 10000
	case DiscountFixed:
		// discount_value is in paisa
		discountAmount = rule.DiscountValue
	default:
		return nil, fmt.Errorf("unknown discount type: %s", rule.DiscountType)
	}

	// Discount cannot exceed original amount
	if discountAmount > req.OriginalAmount {
		discountAmount = req.OriginalAmount
	}

	finalAmount := req.OriginalAmount - discountAmount

	slog.Debug("concession evaluated",
		"rule_id", rule.ID,
		"card_type_id", req.CardTypeID,
		"merchant_category", req.MerchantCategory,
		"original", req.OriginalAmount,
		"discount", discountAmount,
		"final", finalAmount)

	return &EvaluateResult{
		RuleID:         &rule.ID,
		DiscountType:   rule.DiscountType,
		DiscountValue:  rule.DiscountValue,
		DiscountAmount: discountAmount,
		FinalAmount:    finalAmount,
		Applied:        true,
	}, nil
}

// CreateRule creates a new concession rule after validation.
func (s *Service) CreateRule(ctx context.Context, req CreateRuleRequest) (*ConcessionRule, error) {
	if req.CardTypeID <= 0 {
		return nil, fmt.Errorf("card_type_id is required")
	}
	if req.MerchantCategory == "" {
		return nil, fmt.Errorf("merchant_category is required")
	}
	if req.DiscountType != DiscountPercentage && req.DiscountType != DiscountFixed {
		return nil, fmt.Errorf("discount_type must be 'percentage' or 'fixed'")
	}
	if req.DiscountValue < 0 {
		return nil, fmt.Errorf("discount_value must be non-negative")
	}
	if req.DiscountType == DiscountPercentage && req.DiscountValue > 10000 {
		return nil, fmt.Errorf("percentage discount cannot exceed 10000 bps (100%%)")
	}

	rule := &ConcessionRule{
		CardTypeID:       req.CardTypeID,
		MerchantCategory: req.MerchantCategory,
		DiscountType:     req.DiscountType,
		DiscountValue:    req.DiscountValue,
		Active:           true,
	}

	if err := s.repo.Create(ctx, rule); err != nil {
		return nil, fmt.Errorf("creating concession rule: %w", err)
	}

	slog.Info("concession rule created",
		"rule_id", rule.ID,
		"card_type_id", rule.CardTypeID,
		"merchant_category", rule.MerchantCategory,
		"discount_type", rule.DiscountType,
		"discount_value", rule.DiscountValue)

	return rule, nil
}

// UpdateRule updates an existing concession rule.
func (s *Service) UpdateRule(ctx context.Context, id int64, req UpdateRuleRequest) error {
	// Validate discount_type if provided
	if req.DiscountType != nil && *req.DiscountType != DiscountPercentage && *req.DiscountType != DiscountFixed {
		return fmt.Errorf("discount_type must be 'percentage' or 'fixed'")
	}
	if req.DiscountValue != nil && *req.DiscountValue < 0 {
		return fmt.Errorf("discount_value must be non-negative")
	}

	return s.repo.Update(ctx, id, req)
}

// DeleteRule soft-deletes a concession rule.
func (s *Service) DeleteRule(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

// GetRule returns a concession rule by ID.
func (s *Service) GetRule(ctx context.Context, id int64) (*ConcessionRule, error) {
	return s.repo.GetByID(ctx, id)
}

// ListRules returns concession rules matching the filter.
func (s *Service) ListRules(ctx context.Context, filter ListRulesFilter) ([]ConcessionRule, error) {
	return s.repo.List(ctx, filter)
}

// ListActiveForSync returns all active rules for POS sync download.
func (s *Service) ListActiveForSync(ctx context.Context) ([]ConcessionRule, error) {
	return s.repo.ListActiveForSync(ctx)
}
