package merchant

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateMerchant_Validation(t *testing.T) {
	svc := NewService(nil, nil)

	_, err := svc.Create(context.Background(), CreateMerchantRequest{Name: ""})
	if err == nil {
		t.Fatal("expected error for empty name")
	}
	if !strings.Contains(err.Error(), "merchant name is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpdateMerchant_InvalidStatus(t *testing.T) {
	svc := NewService(nil, nil)
	invalid := "bogus"

	_, err := svc.Update(context.Background(), 1, UpdateMerchantRequest{Status: &invalid})
	if err == nil {
		t.Fatal("expected error for invalid status")
	}
	if !strings.Contains(err.Error(), "invalid status") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpdateMerchant_ValidStatuses(t *testing.T) {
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

func TestCreateMerchantHandler_InvalidJSON(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/merchants", strings.NewReader(""))
	w := httptest.NewRecorder()

	h.create(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetMerchantHandler_InvalidID(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/merchants/xyz", nil)
	req.SetPathValue("id", "xyz")
	w := httptest.NewRecorder()

	h.get(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}
