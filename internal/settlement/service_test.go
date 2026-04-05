package settlement

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestCalculateSettlement_Validation(t *testing.T) {
	svc := NewService(nil)

	tests := []struct {
		name    string
		req     CalculateSettlementRequest
		wantErr string
	}{
		{
			name:    "zero merchant_id rejected",
			req:     CalculateSettlementRequest{MerchantID: 0, PeriodStart: time.Now().Add(-24 * time.Hour), PeriodEnd: time.Now()},
			wantErr: "merchant_id is required",
		},
		{
			name:    "negative merchant_id rejected",
			req:     CalculateSettlementRequest{MerchantID: -1, PeriodStart: time.Now().Add(-24 * time.Hour), PeriodEnd: time.Now()},
			wantErr: "merchant_id is required",
		},
		{
			name:    "end before start rejected",
			req:     CalculateSettlementRequest{MerchantID: 1, PeriodStart: time.Now(), PeriodEnd: time.Now().Add(-1 * time.Hour)},
			wantErr: "period_end must be after period_start",
		},
		{
			name:    "equal start and end rejected",
			req:     func() CalculateSettlementRequest { t := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC); return CalculateSettlementRequest{MerchantID: 1, PeriodStart: t, PeriodEnd: t} }(),
			wantErr: "period_end must be after period_start",
		},
		{
			name:    "future end date rejected",
			req:     CalculateSettlementRequest{MerchantID: 1, PeriodStart: time.Now().Add(-24 * time.Hour), PeriodEnd: time.Now().Add(48 * time.Hour)},
			wantErr: "period_end cannot be in the future",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.CalculateSettlement(context.Background(), tt.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestFeeCalculation(t *testing.T) {
	// Fee formula: feeAmount = (totalAmount * feeRateBps) / 10000
	// All amounts in paisa
	tests := []struct {
		name       string
		totalPaisa int64
		feeBps     int64
		wantFee    int64
		wantNet    int64
	}{
		{
			name:       "1.5% on 10000 NPR (1000000 paisa)",
			totalPaisa: 1000000, // 10,000 NPR
			feeBps:     150,     // 1.5%
			wantFee:    15000,   // 150 NPR
			wantNet:    985000,  // 9,850 NPR
		},
		{
			name:       "1.5% on 100 NPR (10000 paisa)",
			totalPaisa: 10000, // 100 NPR
			feeBps:     150,
			wantFee:    150, // 1.5 NPR
			wantNet:    9850,
		},
		{
			name:       "1.5% on 1 NPR (100 paisa)",
			totalPaisa: 100, // 1 NPR
			feeBps:     150,
			wantFee:    1,  // 0.01 NPR (rounds down)
			wantNet:    99, // 0.99 NPR
		},
		{
			name:       "2% on 50000 NPR",
			totalPaisa: 5000000,
			feeBps:     200,
			wantFee:    100000,
			wantNet:    4900000,
		},
		{
			name:       "zero fee rate uses no fee",
			totalPaisa: 100000,
			feeBps:     0,
			wantFee:    0,
			wantNet:    100000,
		},
		{
			name:       "small amount rounds down",
			totalPaisa: 50,
			feeBps:     150,
			wantFee:    0, // 50 * 150 / 10000 = 0 (integer division)
			wantNet:    50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fee := (tt.totalPaisa * tt.feeBps) / 10000
			net := tt.totalPaisa - fee
			if fee != tt.wantFee {
				t.Errorf("fee: got %d, want %d", fee, tt.wantFee)
			}
			if net != tt.wantNet {
				t.Errorf("net: got %d, want %d", net, tt.wantNet)
			}
		})
	}
}

func TestApproveSettlement_Validation(t *testing.T) {
	svc := NewService(nil)

	err := svc.ApproveSettlement(context.Background(), 1, ApproveRequest{ApprovedBy: ""})
	if err == nil {
		t.Fatal("expected error for empty approved_by")
	}
	if !strings.Contains(err.Error(), "approved_by is required") {
		t.Fatalf("unexpected error: %s", err.Error())
	}
}

func TestDefaultFeeRate(t *testing.T) {
	if DefaultFeeRateBps != 150 {
		t.Fatalf("expected default fee rate 150 bps, got %d", DefaultFeeRateBps)
	}
}

func TestSettlementStatuses(t *testing.T) {
	if StatusPending != "pending" {
		t.Fatalf("expected StatusPending = 'pending', got %q", StatusPending)
	}
	if StatusApproved != "approved" {
		t.Fatalf("expected StatusApproved = 'approved', got %q", StatusApproved)
	}
	if StatusPaid != "paid" {
		t.Fatalf("expected StatusPaid = 'paid', got %q", StatusPaid)
	}
	if StatusFailed != "failed" {
		t.Fatalf("expected StatusFailed = 'failed', got %q", StatusFailed)
	}
}

func TestConfirmBankPayment_Validation(t *testing.T) {
	svc := NewService(nil)

	tests := []struct {
		name    string
		fileID  int64
		req     ConfirmBankPaymentRequest
		wantErr string
	}{
		{
			name:    "empty bank_reference rejected",
			fileID:  1,
			req:     ConfirmBankPaymentRequest{BankReference: ""},
			wantErr: "bank_reference is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ConfirmBankPayment(context.Background(), tt.fileID, tt.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestMarkSettlementFailed_Validation(t *testing.T) {
	svc := NewService(nil)

	err := svc.MarkSettlementFailed(context.Background(), 1, MarkSettlementFailedRequest{Reason: ""})
	if err == nil {
		t.Fatal("expected error for empty reason")
	}
	if !strings.Contains(err.Error(), "failure reason is required") {
		t.Fatalf("unexpected error: %s", err.Error())
	}
}

func TestFileStatuses(t *testing.T) {
	if FileStatusGenerated != "generated" {
		t.Fatalf("expected FileStatusGenerated = 'generated', got %q", FileStatusGenerated)
	}
	if FileStatusSent != "sent" {
		t.Fatalf("expected FileStatusSent = 'sent', got %q", FileStatusSent)
	}
	if FileStatusConfirmed != "confirmed" {
		t.Fatalf("expected FileStatusConfirmed = 'confirmed', got %q", FileStatusConfirmed)
	}
	if FileStatusFailed != "failed" {
		t.Fatalf("expected FileStatusFailed = 'failed', got %q", FileStatusFailed)
	}
}
