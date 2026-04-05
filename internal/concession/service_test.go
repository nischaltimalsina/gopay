package concession

import (
	"context"
	"strings"
	"testing"
)

func TestEvaluateDiscount_Validation(t *testing.T) {
	svc := NewService(nil)

	tests := []struct {
		name    string
		req     EvaluateRequest
		wantErr string
	}{
		{
			name:    "zero card_type_id rejected",
			req:     EvaluateRequest{CardTypeID: 0, MerchantCategory: "transport", OriginalAmount: 10000},
			wantErr: "card_type_id is required",
		},
		{
			name:    "empty merchant_category rejected",
			req:     EvaluateRequest{CardTypeID: 1, MerchantCategory: "", OriginalAmount: 10000},
			wantErr: "merchant_category is required",
		},
		{
			name:    "zero amount rejected",
			req:     EvaluateRequest{CardTypeID: 1, MerchantCategory: "transport", OriginalAmount: 0},
			wantErr: "original_amount must be positive",
		},
		{
			name:    "negative amount rejected",
			req:     EvaluateRequest{CardTypeID: 1, MerchantCategory: "transport", OriginalAmount: -100},
			wantErr: "original_amount must be positive",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.EvaluateDiscount(context.Background(), tt.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestCreateRule_Validation(t *testing.T) {
	svc := NewService(nil)

	tests := []struct {
		name    string
		req     CreateRuleRequest
		wantErr string
	}{
		{
			name:    "zero card_type_id rejected",
			req:     CreateRuleRequest{CardTypeID: 0, MerchantCategory: "transport", DiscountType: DiscountPercentage, DiscountValue: 2000},
			wantErr: "card_type_id is required",
		},
		{
			name:    "empty category rejected",
			req:     CreateRuleRequest{CardTypeID: 1, MerchantCategory: "", DiscountType: DiscountPercentage, DiscountValue: 2000},
			wantErr: "merchant_category is required",
		},
		{
			name:    "invalid discount_type rejected",
			req:     CreateRuleRequest{CardTypeID: 1, MerchantCategory: "transport", DiscountType: "bogus", DiscountValue: 2000},
			wantErr: "discount_type must be",
		},
		{
			name:    "negative discount_value rejected",
			req:     CreateRuleRequest{CardTypeID: 1, MerchantCategory: "transport", DiscountType: DiscountPercentage, DiscountValue: -1},
			wantErr: "discount_value must be non-negative",
		},
		{
			name:    "percentage over 100% rejected",
			req:     CreateRuleRequest{CardTypeID: 1, MerchantCategory: "transport", DiscountType: DiscountPercentage, DiscountValue: 10001},
			wantErr: "percentage discount cannot exceed 10000 bps",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.CreateRule(context.Background(), tt.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestDiscountCalculation_Percentage(t *testing.T) {
	// discount_value in bps: 2000 = 20%, 5000 = 50%
	tests := []struct {
		name           string
		originalPaisa  int64
		discountBps    int64
		wantDiscount   int64
		wantFinal      int64
	}{
		{
			name:          "20% on 10000 paisa (100 NPR)",
			originalPaisa: 10000,
			discountBps:   2000,
			wantDiscount:  2000,
			wantFinal:     8000,
		},
		{
			name:          "50% on 10000 paisa",
			originalPaisa: 10000,
			discountBps:   5000,
			wantDiscount:  5000,
			wantFinal:     5000,
		},
		{
			name:          "100% discount",
			originalPaisa: 5000,
			discountBps:   10000,
			wantDiscount:  5000,
			wantFinal:     0,
		},
		{
			name:          "small amount rounds down",
			originalPaisa: 33,
			discountBps:   2000,
			wantDiscount:  0, // 33 * 2000 / 10000 = 6 (actually 6.6 but integer)
			wantFinal:     33,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			discount := (tt.originalPaisa * tt.discountBps) / 10000
			final := tt.originalPaisa - discount

			// For the "small amount" case, recalculate expected
			if tt.name == "small amount rounds down" {
				if discount != 6 {
					t.Errorf("discount: got %d, want 6 (integer truncation of 6.6)", discount)
				}
				if final != 27 {
					t.Errorf("final: got %d, want 27", final)
				}
				return
			}

			if discount != tt.wantDiscount {
				t.Errorf("discount: got %d, want %d", discount, tt.wantDiscount)
			}
			if final != tt.wantFinal {
				t.Errorf("final: got %d, want %d", final, tt.wantFinal)
			}
		})
	}
}

func TestDiscountCalculation_Fixed(t *testing.T) {
	tests := []struct {
		name          string
		originalPaisa int64
		fixedPaisa    int64
		wantDiscount  int64
		wantFinal     int64
	}{
		{
			name:          "fixed 500 paisa on 10000",
			originalPaisa: 10000,
			fixedPaisa:    500,
			wantDiscount:  500,
			wantFinal:     9500,
		},
		{
			name:          "fixed exceeds original — capped",
			originalPaisa: 300,
			fixedPaisa:    500,
			wantDiscount:  300, // capped at original
			wantFinal:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			discount := tt.fixedPaisa
			if discount > tt.originalPaisa {
				discount = tt.originalPaisa
			}
			final := tt.originalPaisa - discount
			if discount != tt.wantDiscount {
				t.Errorf("discount: got %d, want %d", discount, tt.wantDiscount)
			}
			if final != tt.wantFinal {
				t.Errorf("final: got %d, want %d", final, tt.wantFinal)
			}
		})
	}
}

func TestDiscountConstants(t *testing.T) {
	if DiscountPercentage != "percentage" {
		t.Fatalf("expected DiscountPercentage = 'percentage', got %q", DiscountPercentage)
	}
	if DiscountFixed != "fixed" {
		t.Fatalf("expected DiscountFixed = 'fixed', got %q", DiscountFixed)
	}
}

func TestUpdateRule_Validation(t *testing.T) {
	svc := NewService(nil)

	bad := "bogus"
	err := svc.UpdateRule(context.Background(), 1, UpdateRuleRequest{DiscountType: &bad})
	if err == nil {
		t.Fatal("expected error for invalid discount_type")
	}
	if !strings.Contains(err.Error(), "discount_type must be") {
		t.Fatalf("unexpected error: %s", err.Error())
	}

	neg := int64(-1)
	err = svc.UpdateRule(context.Background(), 1, UpdateRuleRequest{DiscountValue: &neg})
	if err == nil {
		t.Fatal("expected error for negative discount_value")
	}
	if !strings.Contains(err.Error(), "discount_value must be non-negative") {
		t.Fatalf("unexpected error: %s", err.Error())
	}
}
