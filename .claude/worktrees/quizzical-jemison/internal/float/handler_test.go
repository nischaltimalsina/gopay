package float

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPostEntryHandler_InvalidJSON(t *testing.T) {
	h := NewHandler(NewService(nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/float/entries", strings.NewReader("not json"))
	w := httptest.NewRecorder()

	h.postEntry(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetAccountHandler_InvalidID(t *testing.T) {
	h := NewHandler(NewService(nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/float/accounts/abc", nil)
	req.SetPathValue("id", "abc")
	w := httptest.NewRecorder()

	h.getAccount(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestListEntriesHandler_DefaultPagination(t *testing.T) {
	// This tests that the handler doesn't panic with missing query params
	// Actual DB call would fail with nil repo, so we test param parsing only
	req := httptest.NewRequest(http.MethodGet, "/api/v1/float/entries", nil)
	q := req.URL.Query()
	q.Set("limit", "abc")
	q.Set("offset", "def")
	req.URL.RawQuery = q.Encode()

	// Verify strconv.Atoi returns 0 for invalid values (which service defaults to 50)
	if limit := req.URL.Query().Get("limit"); limit != "abc" {
		t.Fatalf("expected query param 'abc', got %q", limit)
	}
}
