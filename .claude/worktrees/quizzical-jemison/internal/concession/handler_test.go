package concession

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlerRoutes_Registered(t *testing.T) {
	svc := NewService(nil)
	handler := NewHandler(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// Evaluate endpoint accepts POST
	req := httptest.NewRequest("POST", "/api/v1/concessions/evaluate", strings.NewReader("{}"))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	// Should get 422 (validation error) not 404 - proving route is registered
	if w.Code == http.StatusNotFound {
		t.Fatal("evaluate route not registered")
	}
}

func TestEvaluateHandler_InvalidJSON(t *testing.T) {
	svc := NewService(nil)
	handler := NewHandler(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("POST", "/api/v1/concessions/evaluate", strings.NewReader("bad json"))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid JSON, got %d", w.Code)
	}
}

func TestCreateRuleHandler_InvalidJSON(t *testing.T) {
	svc := NewService(nil)
	handler := NewHandler(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("POST", "/api/v1/concessions/rules", strings.NewReader("bad json"))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestSyncEndpoint_MethodCheck(t *testing.T) {
	svc := NewService(nil)
	handler := NewHandler(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// POST on sync endpoint should fail (requires GET)
	req := httptest.NewRequest("POST", "/api/v1/concessions/sync", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code == http.StatusOK {
		t.Fatal("expected non-200 for POST on GET-only sync endpoint")
	}
}
