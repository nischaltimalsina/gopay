package reporting

import "time"

// NRBReport represents a regulatory report stored in the nrb_reports table.
type NRBReport struct {
	ID          int64      `json:"id"`
	ReportType  string     `json:"report_type"`
	PeriodStart time.Time  `json:"period_start"`
	PeriodEnd   time.Time  `json:"period_end"`
	GeneratedAt time.Time  `json:"generated_at"`
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
	DataJSON    string     `json:"data_json"`
}

// Report types
const (
	ReportTypeDaily   = "daily_summary"
	ReportTypeMonthly = "monthly_aggregate"
	ReportTypeFloat   = "float_position"
)

// DailySummary is the structured data inside a daily NRB report.
type DailySummary struct {
	Date              string `json:"date"`
	TotalTransactions int64  `json:"total_transactions"`
	TotalValue        int64  `json:"total_value"`
	DebitCount        int64  `json:"debit_count"`
	DebitValue        int64  `json:"debit_value"`
	CreditCount       int64  `json:"credit_count"`
	CreditValue       int64  `json:"credit_value"`
	ActiveCards       int64  `json:"active_cards"`
	ActiveMerchants   int64  `json:"active_merchants"`
	ActiveTerminals   int64  `json:"active_terminals"`
	NewCards          int64  `json:"new_cards"`
	FloatPosition     FloatPositionData `json:"float_position"`
}

// FloatPositionData shows the state of float accounts.
type FloatPositionData struct {
	SystemReserve   int64 `json:"system_reserve"`
	EscrowBalance   int64 `json:"escrow_balance"`
	ClearingBalance int64 `json:"clearing_balance"`
	TotalCardBalance int64 `json:"total_card_balance"`
	Difference      int64 `json:"difference"`
}

// TransactionAnalytics provides aggregated transaction stats.
type TransactionAnalytics struct {
	TotalCount     int64              `json:"total_count"`
	TotalValue     int64              `json:"total_value"`
	ByType         []TypeBreakdown    `json:"by_type"`
	ByMerchant     []MerchantBreakdown `json:"by_merchant,omitempty"`
	ByCardType     []CardTypeBreakdown `json:"by_card_type,omitempty"`
}

// TypeBreakdown shows volume/value per transaction type.
type TypeBreakdown struct {
	Type  string `json:"type"`
	Count int64  `json:"count"`
	Value int64  `json:"value"`
}

// MerchantBreakdown shows volume/value per merchant.
type MerchantBreakdown struct {
	MerchantID   int64  `json:"merchant_id"`
	MerchantName string `json:"merchant_name"`
	Count        int64  `json:"count"`
	Value        int64  `json:"value"`
}

// CardTypeBreakdown shows volume/value per card type.
type CardTypeBreakdown struct {
	CardTypeID   int64  `json:"card_type_id"`
	CardTypeName string `json:"card_type_name"`
	Count        int64  `json:"count"`
	Value        int64  `json:"value"`
}

// AgentAlert represents an alert for agent balance/clearing issues.
type AgentAlert struct {
	AgentID      int64  `json:"agent_id"`
	AgentName    string `json:"agent_name"`
	AlertType    string `json:"alert_type"`
	Message      string `json:"message"`
	CurrentValue int64  `json:"current_value"`
	Threshold    int64  `json:"threshold"`
}

// Alert types
const (
	AlertLowBalance    = "low_balance"
	AlertClearingDelay = "clearing_delay"
)

// GenerateReportRequest is the input for generating a report.
type GenerateReportRequest struct {
	ReportType  string    `json:"report_type"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
}

// AnalyticsFilter for querying transaction analytics.
type AnalyticsFilter struct {
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	MerchantID  int64     `json:"merchant_id,omitempty"`
	CardTypeID  int64     `json:"card_type_id,omitempty"`
}
