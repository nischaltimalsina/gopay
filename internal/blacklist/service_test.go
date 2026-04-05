package blacklist

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBlacklistCard_EmptyCardUID(t *testing.T) {
	svc := NewService(nil, nil)
	_, err := svc.BlacklistCard(nil, BlacklistCardRequest{
		Reason:   "stolen",
		ActionBy: "admin",
	})
	if err == nil {
		t.Fatal("expected error for empty card_uid")
	}
	if !strings.Contains(err.Error(), "card_uid is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBlacklistCard_EmptyReason(t *testing.T) {
	svc := NewService(nil, nil)
	_, err := svc.BlacklistCard(nil, BlacklistCardRequest{
		CardUID:  "ABC123",
		ActionBy: "admin",
	})
	if err == nil {
		t.Fatal("expected error for empty reason")
	}
	if !strings.Contains(err.Error(), "reason is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBlacklistCard_InvalidReason(t *testing.T) {
	svc := NewService(nil, nil)
	_, err := svc.BlacklistCard(nil, BlacklistCardRequest{
		CardUID:  "ABC123",
		Reason:   "invalid_reason",
		ActionBy: "admin",
	})
	if err == nil {
		t.Fatal("expected error for invalid reason")
	}
	if !strings.Contains(err.Error(), "invalid reason") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBlacklistCard_EmptyActionBy(t *testing.T) {
	svc := NewService(nil, nil)
	_, err := svc.BlacklistCard(nil, BlacklistCardRequest{
		CardUID: "ABC123",
		Reason:  "stolen",
	})
	if err == nil {
		t.Fatal("expected error for empty action_by")
	}
	if !strings.Contains(err.Error(), "action_by is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUnblacklistCard_EmptyCardUID(t *testing.T) {
	svc := NewService(nil, nil)
	err := svc.UnblacklistCard(nil, "", UnblacklistCardRequest{ActionBy: "admin"})
	if err == nil {
		t.Fatal("expected error for empty card_uid")
	}
	if !strings.Contains(err.Error(), "card_uid is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUnblacklistCard_EmptyActionBy(t *testing.T) {
	svc := NewService(nil, nil)
	err := svc.UnblacklistCard(nil, "ABC123", UnblacklistCardRequest{})
	if err == nil {
		t.Fatal("expected error for empty action_by")
	}
	if !strings.Contains(err.Error(), "action_by is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidReasons(t *testing.T) {
	expected := []string{"lost", "stolen", "fraud", "expired", "damaged", "other"}
	for _, reason := range expected {
		if !ValidReasons[reason] {
			t.Errorf("expected %q to be valid", reason)
		}
	}
	if ValidReasons["invalid"] {
		t.Error("expected 'invalid' to not be valid")
	}
}

func TestBlacklistHandler_InvalidJSON(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/blacklist", strings.NewReader("{invalid"))
	w := httptest.NewRecorder()
	h.blacklistCard(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestUnblacklistHandler_EmptyCardUID(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/blacklist/", strings.NewReader(`{"action_by":"admin"}`))
	req.SetPathValue("cardUID", "")
	w := httptest.NewRecorder()
	h.unblacklistCard(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestNewHandler(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	if h == nil {
		t.Fatal("expected non-nil handler")
	}
}
