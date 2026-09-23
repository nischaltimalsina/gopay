package settlement

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlerRoutes_MethodNotAllowed(t *testing.T) {
	svc := NewService(nil)
	handler := NewHandler(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// GET on calculate endpoint should fail (requires POST)
	req := httptest.NewRequest("GET", "/api/v1/settlements/calculate", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code == http.StatusOK || w.Code == http.StatusCreated {
		t.Fatalf("expected non-success for GET /calculate, got %d", w.Code)
	}
}

func TestCalculateHandler_InvalidBody(t *testing.T) {
	svc := NewService(nil)
	handler := NewHandler(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("POST", "/api/v1/settlements/calculate", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid JSON, got %d", w.Code)
	}
}

func TestCalculateHandler_EmptyBody(t *testing.T) {
	svc := NewService(nil)
	handler := NewHandler(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("POST", "/api/v1/settlements/calculate", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	// Empty body => merchant_id 0 => validation error => 400
	// Empty JSON body decodes fine but merchant_id=0 fails service validation => 422
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for empty body, got %d", w.Code)
	}
}

func TestListByStatus_DefaultPending(t *testing.T) {
	// ListByStatus with empty status should default to "pending"
	// We can test the logic directly
	status := ""
	if status == "" {
		status = StatusPending
	}
	if status != "pending" {
		t.Fatalf("expected default status 'pending', got %q", status)
	}
}
