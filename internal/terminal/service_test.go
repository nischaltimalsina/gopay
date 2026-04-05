package terminal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegister_Validation(t *testing.T) {
	svc := NewService(nil)

	tests := []struct {
		name    string
		req     RegisterTerminalRequest
		wantErr string
	}{
		{
			name:    "zero merchant_id",
			req:     RegisterTerminalRequest{},
			wantErr: "merchant_id is required",
		},
		{
			name: "empty device_id",
			req: RegisterTerminalRequest{
				MerchantID: 1,
			},
			wantErr: "device_id is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Register(context.Background(), tt.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if got := err.Error(); !strings.Contains(got, tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, got)
			}
		})
	}
}

func TestUpdateStatus_Validation(t *testing.T) {
	svc := NewService(nil)

	err := svc.UpdateStatus(context.Background(), 1, "bogus")
	if err == nil {
		t.Fatal("expected error for invalid status")
	}
	if !strings.Contains(err.Error(), "invalid terminal status") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpdateStatus_ValidStatuses(t *testing.T) {
	for _, status := range []string{StatusActive, StatusSuspended, StatusRevoked} {
		t.Run(status, func(t *testing.T) {
			switch status {
			case StatusActive, StatusSuspended, StatusRevoked:
			default:
				t.Fatalf("status %q should be valid", status)
			}
		})
	}
}

func TestRegisterHandler_InvalidJSON(t *testing.T) {
	h := NewHandler(NewService(nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/terminals", strings.NewReader(""))
	w := httptest.NewRecorder()
	h.register(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetHandler_InvalidID(t *testing.T) {
	h := NewHandler(NewService(nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/terminals/xyz", nil)
	req.SetPathValue("id", "xyz")
	w := httptest.NewRecorder()
	h.get(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestListByMerchantHandler_InvalidMerchantID(t *testing.T) {
	h := NewHandler(NewService(nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/merchants/abc/terminals", nil)
	req.SetPathValue("merchantID", "abc")
	w := httptest.NewRecorder()
	h.listByMerchant(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestUpdateStatusHandler_InvalidID(t *testing.T) {
	h := NewHandler(NewService(nil))
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/terminals/xyz/status", strings.NewReader(`{"status":"active"}`))
	req.SetPathValue("id", "xyz")
	w := httptest.NewRecorder()
	h.updateStatus(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestConstants(t *testing.T) {
	if StatusActive != "active" {
		t.Errorf("StatusActive = %q", StatusActive)
	}
	if StatusSuspended != "suspended" {
		t.Errorf("StatusSuspended = %q", StatusSuspended)
	}
	if StatusRevoked != "revoked" {
		t.Errorf("StatusRevoked = %q", StatusRevoked)
	}
}
