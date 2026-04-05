package fraud

import "time"

// FraudAlert represents a detected anomaly or suspicious activity.
// All monetary amounts in paisa (int64).
type FraudAlert struct {
	ID             int64      `json:"id"`
	AlertType      string     `json:"alert_type"`
	Severity       string     `json:"severity"`
	CardUID        *string    `json:"card_uid,omitempty"`
	TerminalID     *int64     `json:"terminal_id,omitempty"`
	MerchantID     *int64     `json:"merchant_id,omitempty"`
	Details        string     `json:"details"`          // JSONB
	Status         string     `json:"status"`
	ResolvedBy     *string    `json:"resolved_by,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	ResolutionNote *string    `json:"resolution_note,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// Alert types
const (
	TypeCounterGap  = "counter_gap"
	TypeSyncAnomaly = "sync_anomaly"
	TypeVelocity    = "velocity"
	TypeMACMismatch = "mac_mismatch"
)

// Alert severities
const (
	SeverityLow      = "low"
	SeverityMedium   = "medium"
	SeverityHigh     = "high"
	SeverityCritical = "critical"
)

// Alert statuses
const (
	StatusOpen          = "open"
	StatusInvestigating = "investigating"
	StatusResolved      = "resolved"
	StatusFalsePositive = "false_positive"
)

// CounterGapDetail is the JSONB detail for counter_gap alerts.
type CounterGapDetail struct {
	ExpectedCounter int64 `json:"expected_counter"`
	ActualCounter   int64 `json:"actual_counter"`
	GapSize         int64 `json:"gap_size"`
	LastTxnID       int64 `json:"last_txn_id,omitempty"`
}

// SyncAnomalyDetail is the JSONB detail for sync_anomaly alerts.
type SyncAnomalyDetail struct {
	LastSyncAt     time.Time `json:"last_sync_at"`
	DaysSilent     int       `json:"days_silent"`
	AvgSyncDaysGap float64   `json:"avg_sync_days_gap"`
	DeviceID       string    `json:"device_id"`
}

// VelocityDetail is the JSONB detail for velocity alerts.
type VelocityDetail struct {
	TxnCount     int64 `json:"txn_count"`
	WindowMinutes int   `json:"window_minutes"`
	TotalAmount  int64 `json:"total_amount"`
	Threshold    int64 `json:"threshold"`
}

// MACMismatchDetail is the JSONB detail for mac_mismatch alerts.
type MACMismatchDetail struct {
	TransactionID int64  `json:"transaction_id"`
	ExpectedMAC   string `json:"expected_mac"`
	ActualMAC     string `json:"actual_mac"`
}

// CreateAlertRequest is used to create a fraud alert programmatically.
type CreateAlertRequest struct {
	AlertType  string  `json:"alert_type"`
	Severity   string  `json:"severity"`
	CardUID    *string `json:"card_uid,omitempty"`
	TerminalID *int64  `json:"terminal_id,omitempty"`
	MerchantID *int64  `json:"merchant_id,omitempty"`
	Details    string  `json:"details"`
}

// ResolveAlertRequest is used to resolve or mark a fraud alert.
type ResolveAlertRequest struct {
	Status         string `json:"status"` // resolved or false_positive
	ResolvedBy     string `json:"resolved_by"`
	ResolutionNote string `json:"resolution_note"`
}

// AlertFilter for querying fraud alerts.
type AlertFilter struct {
	AlertType  string `json:"alert_type,omitempty"`
	Severity   string `json:"severity,omitempty"`
	Status     string `json:"status,omitempty"`
	CardUID    string `json:"card_uid,omitempty"`
	TerminalID *int64 `json:"terminal_id,omitempty"`
	MerchantID *int64 `json:"merchant_id,omitempty"`
	Limit      int    `json:"limit,omitempty"`
	Offset     int    `json:"offset,omitempty"`
}

// AlertCounts aggregates alert counts by status.
type AlertCounts struct {
	Open          int64 `json:"open"`
	Investigating int64 `json:"investigating"`
	Resolved      int64 `json:"resolved"`
	FalsePositive int64 `json:"false_positive"`
	Total         int64 `json:"total"`
}

// CounterGapRow is returned by repository query for counter gap detection.
type CounterGapRow struct {
	CardUID         string `json:"card_uid"`
	TerminalID      int64  `json:"terminal_id"`
	ExpectedCounter int64  `json:"expected_counter"`
	ActualCounter   int64  `json:"actual_counter"`
	GapSize         int64  `json:"gap_size"`
	LastTxnID       int64  `json:"last_txn_id"`
}

// SilentTerminalRow is returned by repository query for sync anomaly detection.
type SilentTerminalRow struct {
	TerminalID int64     `json:"terminal_id"`
	MerchantID int64     `json:"merchant_id"`
	DeviceID   string    `json:"device_id"`
	LastSyncAt time.Time `json:"last_sync_at"`
	DaysSilent int       `json:"days_silent"`
}

// VelocityRow is returned by repository query for velocity check detection.
type VelocityRow struct {
	CardUID     string `json:"card_uid"`
	TerminalID  int64  `json:"terminal_id"`
	TxnCount    int64  `json:"txn_count"`
	TotalAmount int64  `json:"total_amount"`
}

// Detection thresholds (configurable defaults)
const (
	DefaultCounterGapThreshold   = 5      // Flag if card counter jumps by 5+
	DefaultSilentDaysThreshold   = 14     // Flag if terminal silent for 14+ days
	DefaultVelocityWindowMinutes = 60     // 1-hour window for velocity checks
	DefaultVelocityTxnThreshold  = 20     // More than 20 txns in window
	DefaultVelocityAmtThreshold  = 500000 // More than 5000 NPR in window (paisa)
)
