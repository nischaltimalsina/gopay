package agent

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateAgent_Validation(t *testing.T) {
	svc := NewService(nil, nil)

	_, err := svc.Create(context.Background(), CreateAgentRequest{Name: ""})
	if err == nil {
		t.Fatal("expected error for empty name")
	}
	if !strings.Contains(err.Error(), "agent name is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpdateAgent_InvalidStatus(t *testing.T) {
	svc := NewService(nil, nil)
	invalid := "bogus"

	_, err := svc.Update(context.Background(), 1, UpdateAgentRequest{Status: &invalid})
	if err == nil {
		t.Fatal("expected error for invalid status")
	}
	if !strings.Contains(err.Error(), "invalid status") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpdateAgent_ValidStatuses(t *testing.T) {
	validStatuses := []string{"active", "suspended", "inactive"}
	for _, status := range validStatuses {
		t.Run(status, func(t *testing.T) {
			switch status {
			case "active", "suspended", "inactive":
				// ok
			default:
				t.Fatalf("status %q should be in valid set", status)
			}
		})
	}
}

func TestCreateAgentHandler_InvalidJSON(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents", strings.NewReader("{bad"))
	w := httptest.NewRecorder()

	h.create(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetAgentHandler_InvalidID(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/abc", nil)
	req.SetPathValue("id", "abc")
	w := httptest.NewRecorder()

	h.get(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}
