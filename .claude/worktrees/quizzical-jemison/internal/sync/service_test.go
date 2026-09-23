package sync

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestValidateAttestation_Valid(t *testing.T) {
	svc := NewService(nil, nil, nil, nil)
	att := DeviceAttestation{
		AttestationToken:  "valid-token-abc123",
		Timestamp:         time.Now().Unix(),
		AppVersion:        "1.0.0",
		DeviceFingerprint: "device-fp-001",
	}

	// validateAttestation only needs the terminal for potential fingerprint cross-check
	// For now it validates structural fields
	err := svc.validateAttestation(nil, att)
	if err != nil {
		t.Fatalf("expected valid attestation, got error: %v", err)
	}
}

func TestValidateAttestation_EmptyToken(t *testing.T) {
	svc := NewService(nil, nil, nil, nil)
	att := DeviceAttestation{
		Timestamp:         time.Now().Unix(),
		AppVersion:        "1.0.0",
		DeviceFingerprint: "device-fp-001",
	}

	err := svc.validateAttestation(nil, att)
	if err == nil {
		t.Fatal("expected error for empty token")
	}
	if !strings.Contains(err.Error(), "attestation token is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateAttestation_ExpiredTimestamp(t *testing.T) {
	svc := NewService(nil, nil, nil, nil)
	att := DeviceAttestation{
		AttestationToken:  "valid-token",
		Timestamp:         time.Now().Add(-25 * time.Hour).Unix(), // 25 hours old
		AppVersion:        "1.0.0",
		DeviceFingerprint: "device-fp-001",
	}

	err := svc.validateAttestation(nil, att)
	if err == nil {
		t.Fatal("expected error for expired attestation")
	}
	if !strings.Contains(err.Error(), "attestation expired") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateAttestation_FutureTimestamp(t *testing.T) {
	svc := NewService(nil, nil, nil, nil)
	att := DeviceAttestation{
		AttestationToken:  "valid-token",
		Timestamp:         time.Now().Add(1 * time.Hour).Unix(), // 1 hour in the future
		AppVersion:        "1.0.0",
		DeviceFingerprint: "device-fp-001",
	}

	err := svc.validateAttestation(nil, att)
	if err == nil {
		t.Fatal("expected error for future timestamp")
	}
	if !strings.Contains(err.Error(), "future") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateAttestation_EmptyAppVersion(t *testing.T) {
	svc := NewService(nil, nil, nil, nil)
	att := DeviceAttestation{
		AttestationToken:  "valid-token",
		Timestamp:         time.Now().Unix(),
		DeviceFingerprint: "device-fp-001",
	}

	err := svc.validateAttestation(nil, att)
	if err == nil {
		t.Fatal("expected error for empty app version")
	}
	if !strings.Contains(err.Error(), "app_version is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateAttestation_OldAppVersion(t *testing.T) {
	svc := NewService(nil, nil, nil, nil)
	att := DeviceAttestation{
		AttestationToken:  "valid-token",
		Timestamp:         time.Now().Unix(),
		AppVersion:        "0.9.0",
		DeviceFingerprint: "device-fp-001",
	}

	err := svc.validateAttestation(nil, att)
	if err == nil {
		t.Fatal("expected error for old app version")
	}
	if !strings.Contains(err.Error(), "below minimum") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateAttestation_EmptyFingerprint(t *testing.T) {
	svc := NewService(nil, nil, nil, nil)
	att := DeviceAttestation{
		AttestationToken: "valid-token",
		Timestamp:        time.Now().Unix(),
		AppVersion:       "1.0.0",
	}

	err := svc.validateAttestation(nil, att)
	if err == nil {
		t.Fatal("expected error for empty fingerprint")
	}
	if !strings.Contains(err.Error(), "device_fingerprint is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"1.0.1", "1.0.0", 1},
		{"1.0.0", "1.0.1", -1},
		{"2.0.0", "1.9.9", 1},
		{"1.0.0", "2.0.0", -1},
		{"1.10.0", "1.9.0", 1},
		{"1.0", "1.0.0", 0},
		{"0.9.0", "1.0.0", -1},
		{"1.1.0", "1.0.0", 1},
	}

	for _, tt := range tests {
		t.Run(tt.a+"_vs_"+tt.b, func(t *testing.T) {
			got := compareVersions(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("compareVersions(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestParseVersion(t *testing.T) {
	tests := []struct {
		input string
		want  []int
	}{
		{"1.0.0", []int{1, 0, 0}},
		{"2.10.3", []int{2, 10, 3}},
		{"1.0", []int{1, 0}},
		{"3", []int{3}},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := parseVersion(tt.input)
			if len(got) != len(tt.want) {
				t.Fatalf("parseVersion(%q) = %v, want %v", tt.input, got, tt.want)
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf("parseVersion(%q)[%d] = %d, want %d", tt.input, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestProcessSync_EmptyDeviceID(t *testing.T) {
	svc := NewService(nil, nil, nil, nil)
	_, err := svc.ProcessSync(nil, SyncRequest{})
	if err == nil {
		t.Fatal("expected error for empty device_id")
	}
	if !strings.Contains(err.Error(), "device_id is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProcessSync_EmptyBatch(t *testing.T) {
	svc := NewService(nil, nil, nil, nil)
	_, err := svc.ProcessSync(nil, SyncRequest{DeviceID: "dev001"})
	if err == nil {
		t.Fatal("expected error for empty batch")
	}
	if !strings.Contains(err.Error(), "batch must not be empty") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProcessSync_OversizedBatch(t *testing.T) {
	svc := NewService(nil, nil, nil, nil)
	batch := make([]SyncTransactionItem, 1001)
	_, err := svc.ProcessSync(nil, SyncRequest{DeviceID: "dev001", Batch: batch})
	if err == nil {
		t.Fatal("expected error for oversized batch")
	}
	if !strings.Contains(err.Error(), "batch size exceeds maximum") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSyncHandler_InvalidJSON(t *testing.T) {
	h := NewHandler(NewService(nil, nil, nil, nil))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sync", strings.NewReader(""))
	w := httptest.NewRecorder()
	h.processSync(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetReceivableHandler_InvalidMerchantID(t *testing.T) {
	h := NewHandler(NewService(nil, nil, nil, nil))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/receivables/abc", nil)
	req.SetPathValue("merchantID", "abc")
	w := httptest.NewRecorder()
	h.getReceivable(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestConstants(t *testing.T) {
	if MinAppVersion != "1.0.0" {
		t.Errorf("MinAppVersion = %q", MinAppVersion)
	}
	if MaxAttestationAge != 24*time.Hour {
		t.Errorf("MaxAttestationAge = %v", MaxAttestationAge)
	}
}

// --- Batch Signature Verification Tests ---

func computeHMAC(key []byte, batch []SyncTransactionItem) string {
	batchJSON, _ := json.Marshal(batch)
	mac := hmac.New(sha256.New, key)
	mac.Write(batchJSON)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyBatchSignature_ValidSignature(t *testing.T) {
	key := []byte("0123456789abcdef") // 16-byte test key
	svc := NewService(nil, nil, nil, nil, WithMACKey(key), WithEnvironment("production"))

	batch := []SyncTransactionItem{
		{CardUID: "card001", Amount: 10000, Type: "debit", MAC: "aabb", CardCounter: 1, Timestamp: time.Now().Unix()},
	}
	sig := computeHMAC(key, batch)

	err := svc.verifyBatchSignature(SyncRequest{
		DeviceID:  "dev001",
		Signature: sig,
		Batch:     batch,
	})
	if err != nil {
		t.Fatalf("expected valid signature, got error: %v", err)
	}
}

func TestVerifyBatchSignature_InvalidSignature(t *testing.T) {
	key := []byte("0123456789abcdef")
	svc := NewService(nil, nil, nil, nil, WithMACKey(key), WithEnvironment("production"))

	batch := []SyncTransactionItem{
		{CardUID: "card001", Amount: 10000, Type: "debit", MAC: "aabb", CardCounter: 1, Timestamp: time.Now().Unix()},
	}
	// Use wrong key to compute signature
	wrongSig := computeHMAC([]byte("wrongkeywrongkey"), batch)

	err := svc.verifyBatchSignature(SyncRequest{
		DeviceID:  "dev001",
		Signature: wrongSig,
		Batch:     batch,
	})
	if err == nil {
		t.Fatal("expected error for forged signature")
	}
	if !strings.Contains(err.Error(), "signature mismatch") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestVerifyBatchSignature_MissingSignature(t *testing.T) {
	key := []byte("0123456789abcdef")
	svc := NewService(nil, nil, nil, nil, WithMACKey(key), WithEnvironment("production"))

	err := svc.verifyBatchSignature(SyncRequest{
		DeviceID:  "dev001",
		Signature: "",
		Batch:     []SyncTransactionItem{{CardUID: "card001", Amount: 100}},
	})
	if err == nil {
		t.Fatal("expected error for missing signature")
	}
	if !strings.Contains(err.Error(), "batch signature is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestVerifyBatchSignature_InvalidHexEncoding(t *testing.T) {
	key := []byte("0123456789abcdef")
	svc := NewService(nil, nil, nil, nil, WithMACKey(key), WithEnvironment("production"))

	err := svc.verifyBatchSignature(SyncRequest{
		DeviceID:  "dev001",
		Signature: "not-valid-hex!!",
		Batch:     []SyncTransactionItem{{CardUID: "card001", Amount: 100}},
	})
	if err == nil {
		t.Fatal("expected error for invalid hex")
	}
	if !strings.Contains(err.Error(), "invalid signature encoding") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestVerifyBatchSignature_SkippedInDev(t *testing.T) {
	// No MAC key, development mode → should pass without signature
	svc := NewService(nil, nil, nil, nil, WithEnvironment("development"))

	err := svc.verifyBatchSignature(SyncRequest{
		DeviceID: "dev001",
		Batch:    []SyncTransactionItem{{CardUID: "card001", Amount: 100}},
	})
	if err != nil {
		t.Fatalf("expected signature verification to be skipped in dev, got: %v", err)
	}
}

func TestVerifyBatchSignature_RequiredInProduction(t *testing.T) {
	// No MAC key, production mode → should error
	svc := NewService(nil, nil, nil, nil, WithEnvironment("production"))

	err := svc.verifyBatchSignature(SyncRequest{
		DeviceID: "dev001",
		Batch:    []SyncTransactionItem{{CardUID: "card001", Amount: 100}},
	})
	if err == nil {
		t.Fatal("expected error: MAC key required in production")
	}
	if !strings.Contains(err.Error(), "MAC key not configured but required in production") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestVerifyBatchSignature_TamperedBatch(t *testing.T) {
	key := []byte("0123456789abcdef")
	svc := NewService(nil, nil, nil, nil, WithMACKey(key), WithEnvironment("production"))

	// Sign the original batch
	originalBatch := []SyncTransactionItem{
		{CardUID: "card001", Amount: 10000, Type: "debit", MAC: "aabb", CardCounter: 1, Timestamp: time.Now().Unix()},
	}
	sig := computeHMAC(key, originalBatch)

	// Tamper with the batch amount
	tamperedBatch := []SyncTransactionItem{
		{CardUID: "card001", Amount: 99999, Type: "debit", MAC: "aabb", CardCounter: 1, Timestamp: time.Now().Unix()},
	}

	err := svc.verifyBatchSignature(SyncRequest{
		DeviceID:  "dev001",
		Signature: sig,
		Batch:     tamperedBatch,
	})
	if err == nil {
		t.Fatal("expected error for tampered batch")
	}
	if !strings.Contains(err.Error(), "signature mismatch") {
		t.Fatalf("unexpected error: %v", err)
	}
}
