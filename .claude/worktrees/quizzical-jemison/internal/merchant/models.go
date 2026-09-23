package merchant

import "time"

type Merchant struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	Category       string    `json:"category"`
	Location       string    `json:"location"`
	Status         string    `json:"status"`
	SettlementBank string    `json:"settlement_bank"`
	FloatAccountID *int64    `json:"float_account_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateMerchantRequest struct {
	Name           string `json:"name"`
	Category       string `json:"category"`
	Location       string `json:"location"`
	SettlementBank string `json:"settlement_bank"`
}

type UpdateMerchantRequest struct {
	Name           *string `json:"name,omitempty"`
	Category       *string `json:"category,omitempty"`
	Location       *string `json:"location,omitempty"`
	Status         *string `json:"status,omitempty"`
	SettlementBank *string `json:"settlement_bank,omitempty"`
}
