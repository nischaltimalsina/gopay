package transaction

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/doqett/go-payment/pkg/desfire"
)

func TestValidateRequest(t *testing.T) {
	svc := NewService(nil, nil)

	tests := []struct {
		name    string
		req     RecordTransactionRequest
		wantErr string
	}{
		{
			name:    "empty card_uid",
			req:     RecordTransactionRequest{},
			wantErr: "card_uid is required",
		},
		{
			name: "zero terminal_id",
			req: RecordTransactionRequest{
				CardUID: "0102030405060708",
			},
			wantErr: "terminal_id must be positive",
		},
		{
			name: "zero amount",
			req: RecordTransactionRequest{
				CardUID:    "0102030405060708",
				TerminalID: 1,
			},
			wantErr: "amount must be positive (in paisa)",
		},
		{
			name: "negative counter",
			req: RecordTransactionRequest{
				CardUID:     "0102030405060708",
				TerminalID:  1,
				Amount:      1000,
				CardCounter: -1,
			},
			wantErr: "card_counter must be non-negative",
		},
		{
			name: "empty mac",
			req: RecordTransactionRequest{
				CardUID:     "0102030405060708",
				TerminalID:  1,
				Amount:      1000,
				CardCounter: 1,
			},
			wantErr: "mac is required",
		},
		{
			name: "invalid type",
			req: RecordTransactionRequest{
				CardUID:     "0102030405060708",
				TerminalID:  1,
				Amount:      1000,
				CardCounter: 1,
				MAC:         "aabbccdd",
				Type:        "invalid",
			},
			wantErr: "invalid transaction type: invalid",
		},
		{
			name: "valid debit request",
			req: RecordTransactionRequest{
				CardUID:     "0102030405060708",
				TerminalID:  1,
				Amount:      1000,
				CardCounter: 1,
				MAC:         "aabbccdd",
				Type:        TypeDebit,
			},
			wantErr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.validateRequest(tt.req)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if got := err.Error(); got != tt.wantErr {
				t.Fatalf("expected error %q, got %q", tt.wantErr, got)
			}
		})
	}
}

func TestTxnTypeToByte(t *testing.T) {
	tests := []struct {
		input string
		want  byte
	}{
		{TypeDebit, 0x01},
		{TypeCredit, 0x02},
		{TypeRefund, 0x03},
		{"unknown", 0x00},
	}
	for _, tt := range tests {
		got := txnTypeToByte(tt.input)
		if got != tt.want {
			t.Errorf("txnTypeToByte(%q) = 0x%02X, want 0x%02X", tt.input, got, tt.want)
		}
	}
}

func TestBuildMACInput(t *testing.T) {
	b := buildMACInput(1, 1000, -500, 42, 9500, 0x01)
	if len(b) != 21 {
		t.Fatalf("expected 21 bytes, got %d", len(b))
	}

	// Verify TxnID
	txnID := binary.LittleEndian.Uint32(b[0:4])
	if txnID != 1 {
		t.Errorf("txnID = %d, want 1", txnID)
	}

	// Verify Timestamp
	ts := binary.LittleEndian.Uint32(b[4:8])
	if ts != 1000 {
		t.Errorf("timestamp = %d, want 1000", ts)
	}

	// Verify Amount (signed, -500)
	amount := int32(binary.LittleEndian.Uint32(b[8:12]))
	if amount != -500 {
		t.Errorf("amount = %d, want -500", amount)
	}

	// Verify TerminalID
	termID := binary.LittleEndian.Uint32(b[12:16])
	if termID != 42 {
		t.Errorf("terminalID = %d, want 42", termID)
	}

	// Verify Balance
	balance := int32(binary.LittleEndian.Uint32(b[16:20]))
	if balance != 9500 {
		t.Errorf("balance = %d, want 9500", balance)
	}

	// Verify TxnType
	if b[20] != 0x01 {
		t.Errorf("txnType = 0x%02X, want 0x01", b[20])
	}
}

func TestVerifyTransactionMAC_Success(t *testing.T) {
	// Use a known MAC master key
	macMasterKey, _ := hex.DecodeString("00112233445566778899AABBCCDDEEFF")
	cardUID, _ := hex.DecodeString("01020304050607")

	// Derive the per-card MAC key
	macKey, err := desfire.DiversifyKey(macMasterKey, cardUID)
	if err != nil {
		t.Fatalf("DiversifyKey error: %v", err)
	}

	// Build a transaction MAC input
	macInput := buildMACInput(1, 1700000000, -5000, 42, 95000, 0x01)
	mac, err := desfire.TransactionMAC(macKey, macInput)
	if err != nil {
		t.Fatalf("TransactionMAC error: %v", err)
	}

	svc := NewService(nil, macMasterKey)
	valid, err := svc.VerifyTransactionMAC(context.Background(), VerifyMACRequest{
		CardUID:    hex.EncodeToString(cardUID),
		MAC:        hex.EncodeToString(mac),
		TxnID:      1,
		Timestamp:  1700000000,
		Amount:     -5000,
		TerminalID: 42,
		Balance:    95000,
		TxnType:    0x01,
	})
	if err != nil {
		t.Fatalf("VerifyTransactionMAC error: %v", err)
	}
	if valid != true {
		t.Fatal("expected MAC to be valid")
	}
}

func TestVerifyTransactionMAC_InvalidMAC(t *testing.T) {
	macMasterKey, _ := hex.DecodeString("00112233445566778899AABBCCDDEEFF")

	svc := NewService(nil, macMasterKey)
	valid, err := svc.VerifyTransactionMAC(context.Background(), VerifyMACRequest{
		CardUID:    "01020304050607",
		MAC:        "0000000000000000", // Wrong MAC
		TxnID:      1,
		Timestamp:  1700000000,
		Amount:     -5000,
		TerminalID: 42,
		Balance:    95000,
		TxnType:    0x01,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if valid != false {
		t.Fatal("expected MAC to be invalid")
	}
}

func TestVerifyTransactionMAC_NoKey(t *testing.T) {
	svc := NewService(nil, nil)
	_, err := svc.VerifyTransactionMAC(context.Background(), VerifyMACRequest{})
	if err == nil {
		t.Fatal("expected error when no MAC key configured")
	}
	if got := err.Error(); got != "MAC master key not configured" {
		t.Fatalf("unexpected error: %v", got)
	}
}

func TestRecordHandler_InvalidJSON(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/transactions", strings.NewReader(""))
	w := httptest.NewRecorder()
	h.record(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetHandler_InvalidID(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions/xyz", nil)
	req.SetPathValue("id", "xyz")
	w := httptest.NewRecorder()
	h.get(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestMarkSyncedHandler_InvalidID(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/transactions/abc/synced", nil)
	req.SetPathValue("id", "abc")
	w := httptest.NewRecorder()
	h.markSynced(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestVerifyMACHandler_InvalidJSON(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/transactions/verify-mac", strings.NewReader("{invalid"))
	w := httptest.NewRecorder()
	h.verifyMAC(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetLastCounterHandler_EmptyCardUID(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions/card//counter", nil)
	req.SetPathValue("cardUID", "")
	w := httptest.NewRecorder()
	h.getLastCounter(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestConstants(t *testing.T) {
	// Verify status constants match DB constraints
	if StatusPendingSync != "pending_sync" {
		t.Errorf("StatusPendingSync = %q", StatusPendingSync)
	}
	if StatusSynced != "synced" {
		t.Errorf("StatusSynced = %q", StatusSynced)
	}
	if StatusDisputed != "disputed" {
		t.Errorf("StatusDisputed = %q", StatusDisputed)
	}

	// Verify type constants match DB constraints
	if TypeDebit != "debit" {
		t.Errorf("TypeDebit = %q", TypeDebit)
	}
	if TypeCredit != "credit" {
		t.Errorf("TypeCredit = %q", TypeCredit)
	}
	if TypeRefund != "refund" {
		t.Errorf("TypeRefund = %q", TypeRefund)
	}
}
