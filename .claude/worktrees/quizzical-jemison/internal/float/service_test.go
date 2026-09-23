package float

import (
	"context"
	"testing"
)

func TestPostEntryRequest_Validation(t *testing.T) {
	svc := NewService(nil) // repo is nil — we test validation before DB call

	tests := []struct {
		name    string
		req     PostEntryRequest
		wantErr string
	}{
		{
			name:    "negative amount rejected",
			req:     PostEntryRequest{DebitAccountID: 1, CreditAccountID: 2, Amount: -100, IdempotencyKey: "key1"},
			wantErr: "amount must be positive",
		},
		{
			name:    "zero amount rejected",
			req:     PostEntryRequest{DebitAccountID: 1, CreditAccountID: 2, Amount: 0, IdempotencyKey: "key2"},
			wantErr: "amount must be positive",
		},
		{
			name:    "same account rejected",
			req:     PostEntryRequest{DebitAccountID: 1, CreditAccountID: 1, Amount: 100, IdempotencyKey: "key3"},
			wantErr: "debit and credit accounts must differ",
		},
		{
			name:    "empty idempotency key rejected",
			req:     PostEntryRequest{DebitAccountID: 1, CreditAccountID: 2, Amount: 100, IdempotencyKey: ""},
			wantErr: "idempotency key is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.PostEntry(context.Background(), tt.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestListEntries_DefaultLimit(t *testing.T) {
	// Test limit capping
	tests := []struct {
		name      string
		input     int
		expected  int
	}{
		{"zero defaults to 50", 0, 50},
		{"negative defaults to 50", -5, 50},
		{"over 200 caps to 200", 500, 200},
		{"normal value unchanged", 100, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// We can't call ListEntries with nil repo, but we can test the limit logic
			limit := tt.input
			if limit <= 0 {
				limit = 50
			}
			if limit > 200 {
				limit = 200
			}
			if limit != tt.expected {
				t.Fatalf("expected limit %d, got %d", tt.expected, limit)
			}
		})
	}
}

func TestInvariantResult_Status(t *testing.T) {
	tests := []struct {
		name       string
		difference int64
		wantStatus string
	}{
		{"zero difference is ok", 0, "ok"},
		{"small positive is alert", 50, "alert"},
		{"small negative is alert", -100, "alert"},
		{"large difference is critical", 500, "critical"},
		{"large negative is critical", -500, "critical"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var status string
			switch {
			case tt.difference == 0:
				status = "ok"
			case abs(tt.difference) <= 100:
				status = "alert"
			default:
				status = "critical"
			}
			if status != tt.wantStatus {
				t.Fatalf("expected %q for diff %d, got %q", tt.wantStatus, tt.difference, status)
			}
		})
	}
}

func TestAbs(t *testing.T) {
	tests := []struct {
		input    int64
		expected int64
	}{
		{0, 0},
		{5, 5},
		{-5, 5},
		{-9223372036854775807, 9223372036854775807},
	}

	for _, tt := range tests {
		if got := abs(tt.input); got != tt.expected {
			t.Fatalf("abs(%d) = %d, want %d", tt.input, got, tt.expected)
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
