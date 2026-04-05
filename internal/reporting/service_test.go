package reporting

import (
	"strings"
	"testing"
	"time"
)

func TestReportTypeConstants(t *testing.T) {
	if ReportTypeDaily != "daily_summary" {
		t.Fatalf("expected ReportTypeDaily = 'daily_summary', got %q", ReportTypeDaily)
	}
	if ReportTypeMonthly != "monthly_aggregate" {
		t.Fatalf("expected ReportTypeMonthly = 'monthly_aggregate', got %q", ReportTypeMonthly)
	}
	if ReportTypeFloat != "float_position" {
		t.Fatalf("expected ReportTypeFloat = 'float_position', got %q", ReportTypeFloat)
	}
}

func TestAlertTypeConstants(t *testing.T) {
	if AlertLowBalance != "low_balance" {
		t.Fatalf("expected 'low_balance', got %q", AlertLowBalance)
	}
	if AlertClearingDelay != "clearing_delay" {
		t.Fatalf("expected 'clearing_delay', got %q", AlertClearingDelay)
	}
}

func TestAnalyticsFilter_Validation(t *testing.T) {
	svc := NewService(nil, nil)

	// Period end before start
	_, err := svc.GetTransactionAnalytics(nil, AnalyticsFilter{
		PeriodStart: time.Now(),
		PeriodEnd:   time.Now().Add(-24 * time.Hour),
	})
	if err == nil {
		t.Fatal("expected error for end before start")
	}
	if !strings.Contains(err.Error(), "period_end must be after period_start") {
		t.Fatalf("unexpected error: %s", err.Error())
	}
}

func TestNewService(t *testing.T) {
	svc := NewService(nil, nil)
	if svc == nil {
		t.Fatal("expected non-nil service")
	}
}

func TestDailySummary_Structure(t *testing.T) {
	// Verify DailySummary has all NRB-required fields
	summary := DailySummary{
		Date:              "2025-01-01",
		TotalTransactions: 100,
		TotalValue:        5000000,
		DebitCount:        80,
		DebitValue:        4000000,
		CreditCount:       20,
		CreditValue:       1000000,
		ActiveCards:        500,
		ActiveMerchants:   25,
		ActiveTerminals:   30,
		NewCards:          5,
		FloatPosition: FloatPositionData{
			SystemReserve:    10000000,
			EscrowBalance:    10000000,
			ClearingBalance:  0,
			TotalCardBalance: 10000000,
			Difference:       0,
		},
	}

	if summary.TotalTransactions != summary.DebitCount+summary.CreditCount {
		t.Fatalf("total transactions should = debit + credit")
	}
	if summary.TotalValue != summary.DebitValue+summary.CreditValue {
		t.Fatalf("total value should = debit + credit value")
	}
	if summary.FloatPosition.Difference != 0 {
		t.Fatalf("float should be balanced")
	}
}

func TestAgentAlert_LowBalance(t *testing.T) {
	alert := AgentAlert{
		AgentID:      1,
		AgentName:    "Test Agent",
		AlertType:    AlertLowBalance,
		Message:      "balance below threshold",
		CurrentValue: 100000,
		Threshold:    500000,
	}

	if alert.CurrentValue >= alert.Threshold {
		t.Fatal("low balance alert: current should be below threshold")
	}
}
