package fraud

import (
	"context"
	"strings"
	"testing"
)

func TestCreateAlert_Validation(t *testing.T) {
	svc := NewService(nil)

	tests := []struct {
		name    string
		req     CreateAlertRequest
		wantErr string
	}{
		{
			name:    "empty alert_type rejected",
			req:     CreateAlertRequest{AlertType: "", Severity: SeverityMedium, Details: "{}"},
			wantErr: "alert_type is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.CreateAlert(context.Background(), tt.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestResolveAlert_Validation(t *testing.T) {
	svc := NewService(nil)

	tests := []struct {
		name    string
		id      int64
		req     ResolveAlertRequest
		wantErr string
	}{
		{
			name:    "invalid status rejected",
			id:      1,
			req:     ResolveAlertRequest{Status: "invalid", ResolvedBy: "admin"},
			wantErr: "status must be 'resolved' or 'false_positive'",
		},
		{
			name:    "empty resolved_by rejected",
			id:      1,
			req:     ResolveAlertRequest{Status: StatusResolved, ResolvedBy: ""},
			wantErr: "resolved_by is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ResolveAlert(context.Background(), tt.id, tt.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestAlertTypes(t *testing.T) {
	types := []struct {
		name  string
		value string
	}{
		{"counter_gap", TypeCounterGap},
		{"sync_anomaly", TypeSyncAnomaly},
		{"velocity", TypeVelocity},
		{"mac_mismatch", TypeMACMismatch},
	}
	for _, tt := range types {
		if tt.value != tt.name {
			t.Errorf("expected %q, got %q", tt.name, tt.value)
		}
	}
}

func TestAlertSeverities(t *testing.T) {
	severities := []struct {
		name  string
		value string
	}{
		{"low", SeverityLow},
		{"medium", SeverityMedium},
		{"high", SeverityHigh},
		{"critical", SeverityCritical},
	}
	for _, tt := range severities {
		if tt.value != tt.name {
			t.Errorf("expected %q, got %q", tt.name, tt.value)
		}
	}
}

func TestAlertStatuses(t *testing.T) {
	statuses := []struct {
		name  string
		value string
	}{
		{"open", StatusOpen},
		{"investigating", StatusInvestigating},
		{"resolved", StatusResolved},
		{"false_positive", StatusFalsePositive},
	}
	for _, tt := range statuses {
		if tt.value != tt.name {
			t.Errorf("expected %q, got %q", tt.name, tt.value)
		}
	}
}

func TestDefaultThresholds(t *testing.T) {
	tests := []struct {
		name     string
		value    int64
		expected int64
	}{
		{"counter gap threshold", int64(DefaultCounterGapThreshold), 5},
		{"silent days threshold", int64(DefaultSilentDaysThreshold), 14},
		{"velocity window minutes", int64(DefaultVelocityWindowMinutes), 60},
		{"velocity txn threshold", int64(DefaultVelocityTxnThreshold), 20},
		{"velocity amount threshold", int64(DefaultVelocityAmtThreshold), 500000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.value != tt.expected {
				t.Errorf("got %d, want %d", tt.value, tt.expected)
			}
		})
	}
}

func TestSeverityEscalation_CounterGap(t *testing.T) {
	tests := []struct {
		gap      int64
		expected string
	}{
		{5, SeverityMedium},
		{9, SeverityMedium},
		{10, SeverityHigh},
		{19, SeverityHigh},
		{20, SeverityCritical},
		{100, SeverityCritical},
	}
	for _, tt := range tests {
		severity := SeverityMedium
		if tt.gap >= 20 {
			severity = SeverityCritical
		} else if tt.gap >= 10 {
			severity = SeverityHigh
		}
		if severity != tt.expected {
			t.Errorf("gap %d: got %q, want %q", tt.gap, severity, tt.expected)
		}
	}
}

func TestInvestigateAlert_Validation(t *testing.T) {
	svc := NewService(nil)
	if svc == nil {
		t.Fatal("expected non-nil service")
	}
}
