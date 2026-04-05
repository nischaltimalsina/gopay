package card

import "time"

// Card represents a physical NFC card in the system.
type Card struct {
	ID              int64      `json:"id"`
	UID             string     `json:"uid"`
	CardTypeID      int64      `json:"card_type_id"`
	Status          string     `json:"status"`
	BalanceSnapshot int64      `json:"balance_snapshot"`
	IssuedAt        time.Time  `json:"issued_at"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
	Region          string     `json:"region,omitempty"`
	AgentID         *int64     `json:"agent_id,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// Card statuses
const (
	StatusActive      = "active"
	StatusSuspended   = "suspended"
	StatusExpired     = "expired"
	StatusBlacklisted = "blacklisted"
)

// CardType represents a card type with hardware-enforced limits.
type CardType struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	Label            string    `json:"label"`
	Color            string    `json:"color"`
	MaxBalance       int64     `json:"max_balance"`
	MaxDebitPerTxn   int64     `json:"max_debit_per_txn"`
	OfflineSpendLimit int64   `json:"offline_spend_limit"`
	CreatedAt        time.Time `json:"created_at"`
}

// TopUpRequest is the payload for topping up a card via an agent.
type TopUpRequest struct {
	AgentID        int64  `json:"agent_id"`
	CardUID        string `json:"card_uid"`
	Amount         int64  `json:"amount"`
	IdempotencyKey string `json:"idempotency_key"`
}

// TopUpResponse is returned after a successful top-up.
type TopUpResponse struct {
	CardUID        string `json:"card_uid"`
	PreviousBalance int64 `json:"previous_balance"`
	NewBalance     int64  `json:"new_balance"`
	Amount         int64  `json:"amount"`
	LedgerEntryID  int64  `json:"ledger_entry_id"`
}

// ListCardsFilter for querying cards.
type ListCardsFilter struct {
	Status     string `json:"status,omitempty"`
	CardTypeID int64  `json:"card_type_id,omitempty"`
	AgentID    int64  `json:"agent_id,omitempty"`
}
