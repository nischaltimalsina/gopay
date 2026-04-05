package card

import (
	"testing"
)

func TestTopUpRequest_Validation(t *testing.T) {
	svc := NewService(nil, nil, nil, nil)

	tests := []struct {
		name    string
		req     TopUpRequest
		wantErr string
	}{
		{
			name:    "zero amount",
			req:     TopUpRequest{AgentID: 1, CardUID: "ABC123", Amount: 0, IdempotencyKey: "key1"},
			wantErr: "amount must be positive",
		},
		{
			name:    "negative amount",
			req:     TopUpRequest{AgentID: 1, CardUID: "ABC123", Amount: -100, IdempotencyKey: "key1"},
			wantErr: "amount must be positive",
		},
		{
			name:    "empty card uid",
			req:     TopUpRequest{AgentID: 1, Amount: 1000, IdempotencyKey: "key1"},
			wantErr: "card_uid is required",
		},
		{
			name:    "empty idempotency key",
			req:     TopUpRequest{AgentID: 1, CardUID: "ABC123", Amount: 1000},
			wantErr: "idempotency_key is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.TopUpCard(nil, tt.req)
			if err == nil {
				t.Fatal("expected error")
			}
			if got := err.Error(); got != tt.wantErr && !contains(got, tt.wantErr) {
				t.Errorf("got %q, want substring %q", got, tt.wantErr)
			}
		})
	}
}

func TestCardStatuses(t *testing.T) {
	if StatusActive != "active" {
		t.Errorf("StatusActive = %q", StatusActive)
	}
	if StatusSuspended != "suspended" {
		t.Errorf("StatusSuspended = %q", StatusSuspended)
	}
	if StatusExpired != "expired" {
		t.Errorf("StatusExpired = %q", StatusExpired)
	}
	if StatusBlacklisted != "blacklisted" {
		t.Errorf("StatusBlacklisted = %q", StatusBlacklisted)
	}
}

func TestListCardsFilter(t *testing.T) {
	filter := ListCardsFilter{
		Status:     "active",
		CardTypeID: 1,
		AgentID:    5,
	}
	if filter.Status != "active" {
		t.Errorf("expected active, got %s", filter.Status)
	}
	if filter.CardTypeID != 1 {
		t.Errorf("expected 1, got %d", filter.CardTypeID)
	}
	if filter.AgentID != 5 {
		t.Errorf("expected 5, got %d", filter.AgentID)
	}
}

func TestHandlerRoutes(t *testing.T) {
	h := NewHandler(NewService(nil, nil, nil, nil))
	if h == nil {
		t.Fatal("expected non-nil handler")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsInner(s, sub))
}

func containsInner(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
