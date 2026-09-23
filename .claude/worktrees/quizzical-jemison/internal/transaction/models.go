package transaction

import "time"

// Transaction represents a card transaction (debit/credit/refund).
// All amounts are in paisa (int64). Status tracks sync lifecycle.
type Transaction struct {
	ID          int64      `json:"id"`
	CardUID     string     `json:"card_uid"`
	TerminalID  int64      `json:"terminal_id"`
	Amount      int64      `json:"amount"`
	Type        string     `json:"type"`
	MAC         string     `json:"mac"`
	SequenceNo  int64      `json:"sequence_no"`
	CardCounter int64      `json:"card_counter"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	SyncedAt    *time.Time `json:"synced_at,omitempty"`
}

// Transaction statuses
const (
	StatusPendingSync = "pending_sync"
	StatusSynced      = "synced"
	StatusDisputed    = "disputed"
)

// Transaction types
const (
	TypeDebit  = "debit"
	TypeCredit = "credit"
	TypeRefund = "refund"
)

// RecordTransactionRequest is used by POS sync to submit transactions.
type RecordTransactionRequest struct {
	CardUID     string `json:"card_uid"`
	TerminalID  int64  `json:"terminal_id"`
	Amount      int64  `json:"amount"`
	Type        string `json:"type"`
	MAC         string `json:"mac"`
	CardCounter int64  `json:"card_counter"`
	Timestamp   int64  `json:"timestamp"`
}

// VerifyMACRequest is used to verify a transaction MAC server-side.
type VerifyMACRequest struct {
	CardUID     string `json:"card_uid"`
	MAC         string `json:"mac"`
	TxnID       uint32 `json:"txn_id"`
	Timestamp   uint32 `json:"timestamp"`
	Amount      int32  `json:"amount"`
	TerminalID  uint32 `json:"terminal_id"`
	Balance     int32  `json:"balance"`
	TxnType     byte   `json:"txn_type"`
}

// TransactionFilter for querying transactions.
type TransactionFilter struct {
	CardUID    string `json:"card_uid,omitempty"`
	TerminalID *int64 `json:"terminal_id,omitempty"`
	Status     string `json:"status,omitempty"`
	Limit      int    `json:"limit,omitempty"`
	Offset     int    `json:"offset,omitempty"`
}
