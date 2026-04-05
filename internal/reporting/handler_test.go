package reporting

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGenerateDailyHandler_InvalidJSON(t *testing.T) {
	svc := NewService(nil, nil)
	handler := NewHandler(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("POST", "/api/v1/reports/daily", strings.NewReader("bad"))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGenerateDailyHandler_InvalidDate(t *testing.T) {
	svc := NewService(nil, nil)
	handler := NewHandler(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("POST", "/api/v1/reports/daily", strings.NewReader(`{"date":"not-a-date"}`))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestAnalyticsHandler_MissingDates(t *testing.T) {
	svc := NewService(nil, nil)
	handler := NewHandler(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/api/v1/analytics/transactions", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing dates, got %d", w.Code)
	}
}

func TestAnalyticsHandler_InvalidDates(t *testing.T) {
	svc := NewService(nil, nil)
	handler := NewHandler(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/api/v1/analytics/transactions?from=bad&to=bad", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid dates, got %d", w.Code)
	}
}

func TestRoutesRegistered(t *testing.T) {
	svc := NewService(nil, nil)
	handler := NewHandler(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// Check that float-position route is registered (POST triggers nil repo, but proves route exists)
	req := httptest.NewRequest("GET", "/api/v1/reports/float-position", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	// GET on a POST-only route returns 405 (not 404), proving route is registered
	if w.Code == http.StatusNotFound {
		t.Fatal("float-position route not registered")
	}
}
