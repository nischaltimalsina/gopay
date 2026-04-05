package settlement

import "time"

// Settlement represents a merchant payout calculated from SYNCED transactions.
type Settlement struct {
	ID          int64      `json:"id"`
	MerchantID  int64      `json:"merchant_id"`
	PeriodStart time.Time  `json:"period_start"`
	PeriodEnd   time.Time  `json:"period_end"`
	TotalAmount int64      `json:"total_amount"`
	FeeAmount   int64      `json:"fee_amount"`
	NetAmount   int64      `json:"net_amount"`
	Status      string     `json:"status"`
	SettledAt   *time.Time `json:"settled_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// Settlement statuses
const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusPaid     = "paid"
	StatusFailed   = "failed"
)

// CalculateSettlementRequest is the input for calculating a merchant settlement.
type CalculateSettlementRequest struct {
	MerchantID int64     `json:"merchant_id"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd  time.Time  `json:"period_end"`
	FeeRateBps int64      `json:"fee_rate_bps"` // Fee in basis points (100 = 1%)
}

// ApproveRequest is used to approve a pending settlement.
type ApproveRequest struct {
	ApprovedBy string `json:"approved_by"`
}

// SettlementSummary is returned for merchant-facing settlement queries.
type SettlementSummary struct {
	TotalPending  int64 `json:"total_pending"`
	TotalApproved int64 `json:"total_approved"`
	TotalPaid     int64 `json:"total_paid"`
	Count         int64 `json:"count"`
}

// Default fee rate: 150 basis points = 1.5%
const DefaultFeeRateBps = 150

// SettlementFile represents a bank settlement file (CSV) containing one or more settlements.
type SettlementFile struct {
	ID           int64      `json:"id"`
	Filename     string     `json:"filename"`
	FileFormat   string     `json:"file_format"`
	TotalRecords int        `json:"total_records"`
	TotalAmount  int64      `json:"total_amount"`
	TotalFees    int64      `json:"total_fees"`
	TotalNet     int64      `json:"total_net"`
	Status       string     `json:"status"`
	SentAt       *time.Time `json:"sent_at,omitempty"`
	ConfirmedAt  *time.Time `json:"confirmed_at,omitempty"`
	ErrorMessage *string    `json:"error_message,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// Settlement file statuses
const (
	FileStatusGenerated = "generated"
	FileStatusSent      = "sent"
	FileStatusConfirmed = "confirmed"
	FileStatusFailed    = "failed"
)

// ConfirmBankPaymentRequest is used when bank confirms payment for a settlement file.
type ConfirmBankPaymentRequest struct {
	BankReference string `json:"bank_reference"`
}

// SettlementFileRecord is a single line in a bank settlement CSV.
type SettlementFileRecord struct {
	SettlementID   int64  `json:"settlement_id"`
	MerchantID     int64  `json:"merchant_id"`
	MerchantName   string `json:"merchant_name"`
	SettlementBank string `json:"settlement_bank"`
	PeriodStart    string `json:"period_start"`
	PeriodEnd      string `json:"period_end"`
	TotalAmount    int64  `json:"total_amount"`
	FeeAmount      int64  `json:"fee_amount"`
	NetAmount      int64  `json:"net_amount"`
}

// MarkSettlementFailedRequest is used to mark a settlement as failed (bank rejection).
type MarkSettlementFailedRequest struct {
	Reason string `json:"reason"`
}
