package float

import "time"

type FloatAccount struct {
	ID         int64     `json:"id"`
	EntityType string    `json:"entity_type"`
	EntityID   *int64    `json:"entity_id,omitempty"`
	Label      string    `json:"label"`
	Balance    int64     `json:"balance"`
	Currency   string    `json:"currency"`
	CreatedAt  time.Time `json:"created_at"`
}

type LedgerEntry struct {
	ID             int64     `json:"id"`
	DebitAccountID int64     `json:"debit_account_id"`
	CreditAccountID int64   `json:"credit_account_id"`
	Amount         int64     `json:"amount"`
	EntryType      string    `json:"entry_type"`
	Reference      string    `json:"reference"`
	IdempotencyKey string    `json:"idempotency_key"`
	CreatedAt      time.Time `json:"created_at"`
}

type PostEntryRequest struct {
	DebitAccountID  int64  `json:"debit_account_id"`
	CreditAccountID int64  `json:"credit_account_id"`
	Amount          int64  `json:"amount"`
	EntryType       string `json:"entry_type"`
	Reference       string `json:"reference"`
	IdempotencyKey  string `json:"idempotency_key"`
}

type InvariantResult struct {
	TotalCardBalance int64     `json:"total_card_balance"`
	SystemReserve    int64     `json:"system_reserve"`
	EscrowBalance    int64     `json:"escrow_balance"`
	ClearingBalance  int64     `json:"clearing_balance"`
	Difference       int64     `json:"difference"`
	Status           string    `json:"status"`
	CheckedAt        time.Time `json:"checked_at"`
}
