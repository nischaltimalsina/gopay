package concession

import "time"

// ConcessionRule maps a card type + merchant category to a discount.
// Evaluation: (card_type_id, merchant_category) → (discount_type, discount_value)
type ConcessionRule struct {
	ID               int64     `json:"id"`
	CardTypeID       int64     `json:"card_type_id"`
	MerchantCategory string    `json:"merchant_category"`
	DiscountType     string    `json:"discount_type"`
	DiscountValue    int64     `json:"discount_value"`
	Active           bool      `json:"active"`
	CreatedAt        time.Time `json:"created_at"`
}

// Discount types
const (
	DiscountPercentage = "percentage" // discount_value is in basis points (2000 = 20%)
	DiscountFixed      = "fixed"      // discount_value is in paisa
)

// CreateRuleRequest is the payload for creating a new concession rule.
type CreateRuleRequest struct {
	CardTypeID       int64  `json:"card_type_id"`
	MerchantCategory string `json:"merchant_category"`
	DiscountType     string `json:"discount_type"`
	DiscountValue    int64  `json:"discount_value"`
}

// UpdateRuleRequest is used to update an existing concession rule.
type UpdateRuleRequest struct {
	DiscountType  *string `json:"discount_type,omitempty"`
	DiscountValue *int64  `json:"discount_value,omitempty"`
	Active        *bool   `json:"active,omitempty"`
}

// EvaluateRequest is what the POS sends to compute a discount for a transaction.
type EvaluateRequest struct {
	CardTypeID       int64  `json:"card_type_id"`
	MerchantCategory string `json:"merchant_category"`
	OriginalAmount   int64  `json:"original_amount"` // in paisa
}

// EvaluateResult is what the server returns after evaluating concession.
type EvaluateResult struct {
	RuleID         *int64 `json:"rule_id,omitempty"`
	DiscountType   string `json:"discount_type"`
	DiscountValue  int64  `json:"discount_value"`
	DiscountAmount int64  `json:"discount_amount"` // calculated discount in paisa
	FinalAmount    int64  `json:"final_amount"`    // original - discount in paisa
	Applied        bool   `json:"applied"`
}

// ListRulesFilter for querying concession rules.
type ListRulesFilter struct {
	CardTypeID       int64  `json:"card_type_id,omitempty"`
	MerchantCategory string `json:"merchant_category,omitempty"`
	ActiveOnly       bool   `json:"active_only,omitempty"`
}
