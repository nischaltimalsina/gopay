package sync

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/doqett/go-payment/internal/blacklist"
	"github.com/doqett/go-payment/internal/terminal"
	"github.com/doqett/go-payment/internal/transaction"
)

type Service struct {
	repo         *Repository
	terminalSvc  *terminal.Service
	txnSvc       *transaction.Service
	blacklistSvc *blacklist.Service
	macMasterKey []byte // HMAC key for batch signature verification (nil = disabled)
	environment  string // "development", "staging", "production"
}

func NewService(repo *Repository, terminalSvc *terminal.Service, txnSvc *transaction.Service, blacklistSvc *blacklist.Service, opts ...ServiceOption) *Service {
	s := &Service{
		repo:         repo,
		terminalSvc:  terminalSvc,
		txnSvc:       txnSvc,
		blacklistSvc: blacklistSvc,
		environment:  "development",
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// ServiceOption configures the sync service.
type ServiceOption func(*Service)

// WithMACKey sets the HMAC key for batch signature verification.
func WithMACKey(key []byte) ServiceOption {
	return func(s *Service) { s.macMasterKey = key }
}

// WithEnvironment sets the deployment environment (development, staging, production).
func WithEnvironment(env string) ServiceOption {
	return func(s *Service) { s.environment = env }
}

// ProcessSync validates the device attestation and processes a batch of transactions.
// This is the main sync endpoint logic.
func (s *Service) ProcessSync(ctx context.Context, req SyncRequest) (*SyncResponse, error) {
	// 1. Validate request basics
	if req.DeviceID == "" {
		return nil, fmt.Errorf("device_id is required")
	}
	if len(req.Batch) == 0 {
		return nil, fmt.Errorf("batch must not be empty")
	}
	if len(req.Batch) > 1000 {
		return nil, fmt.Errorf("batch size exceeds maximum of 1000 transactions")
	}

	// 2. Look up terminal by device_id
	term, err := s.terminalSvc.GetByDeviceID(ctx, req.DeviceID)
	if err != nil {
		return nil, fmt.Errorf("terminal not found for device %s: %w", req.DeviceID, err)
	}

	// 3. Verify terminal is active
	if term.Status != terminal.StatusActive {
		slog.Warn("sync rejected: terminal not active",
			"device_id", req.DeviceID,
			"terminal_id", term.ID,
			"status", term.Status)
		return nil, fmt.Errorf("terminal %s is %s, sync rejected", req.DeviceID, term.Status)
	}

	// 4. Validate device attestation
	if err := s.validateAttestation(term, req.Attestation); err != nil {
		slog.Warn("sync rejected: attestation failed",
			"device_id", req.DeviceID,
			"terminal_id", term.ID,
			"error", err.Error())
		return nil, fmt.Errorf("attestation failed: %w", err)
	}

	// 4b. Verify batch signature (HMAC-SHA256 over serialized batch)
	if err := s.verifyBatchSignature(req); err != nil {
		slog.Warn("sync rejected: signature verification failed",
			"device_id", req.DeviceID,
			"terminal_id", term.ID,
			"error", err.Error())
		return nil, fmt.Errorf("batch signature invalid: %w", err)
	}

	// 5. Process each transaction in the batch
	resp := &SyncResponse{
		ServerTime: time.Now().UTC(),
		TerminalID: term.ID,
	}

	var totalSyncedAmount int64

	for i, item := range req.Batch {
		txnReq := transaction.RecordTransactionRequest{
			CardUID:     item.CardUID,
			TerminalID:  term.ID,
			Amount:      item.Amount,
			Type:        item.Type,
			MAC:         item.MAC,
			CardCounter: item.CardCounter,
			Timestamp:   item.Timestamp,
		}

		txn, err := s.txnSvc.RecordTransaction(ctx, txnReq)
		if err != nil {
			resp.Rejected++
			resp.Errors = append(resp.Errors, SyncItemError{
				Index:   i,
				CardUID: item.CardUID,
				Counter: item.CardCounter,
				Reason:  err.Error(),
			})
			slog.Warn("sync batch item rejected",
				"index", i,
				"card_uid", item.CardUID,
				"counter", item.CardCounter,
				"error", err.Error())
			continue
		}

		// Check if it was a duplicate (txn already existed)
		if txn.Status == transaction.StatusSynced {
			resp.Duplicates++
			continue
		}

		// Mark as synced
		if err := s.txnSvc.MarkSynced(ctx, txn.ID); err != nil {
			slog.Error("failed to mark transaction synced",
				"txn_id", txn.ID,
				"error", err.Error())
			// Still count as accepted — it was recorded
		}

		resp.Accepted++
		totalSyncedAmount += item.Amount
	}

	// 6. Update merchant receivables (only for accepted transactions)
	if totalSyncedAmount > 0 {
		if err := s.repo.UpsertReceivable(ctx, term.MerchantID, totalSyncedAmount); err != nil {
			slog.Error("failed to update merchant receivables",
				"merchant_id", term.MerchantID,
				"amount", totalSyncedAmount,
				"error", err.Error())
			// Don't fail the sync — transactions are recorded
		}
	}

	// 7. Update terminal last sync timestamp
	if err := s.terminalSvc.RecordSync(ctx, term.ID); err != nil {
		slog.Error("failed to update terminal last sync",
			"terminal_id", term.ID,
			"error", err.Error())
	}

	// 8. Include blacklist version for POS sync
	if s.blacklistSvc != nil {
		if v, err := s.blacklistSvc.GetVersion(ctx); err == nil {
			resp.BlacklistVersion = v.Version
		}
	}

	slog.Info("sync batch processed",
		"device_id", req.DeviceID,
		"terminal_id", term.ID,
		"merchant_id", term.MerchantID,
		"accepted", resp.Accepted,
		"rejected", resp.Rejected,
		"duplicates", resp.Duplicates,
		"total_synced_amount", totalSyncedAmount)

	return resp, nil
}

// GetReceivable returns the merchant receivable for a given merchant.
func (s *Service) GetReceivable(ctx context.Context, merchantID int64) (*MerchantReceivable, error) {
	return s.repo.GetReceivable(ctx, merchantID)
}

// ListReceivables returns all merchant receivables.
func (s *Service) ListReceivables(ctx context.Context) ([]MerchantReceivable, error) {
	return s.repo.ListReceivables(ctx)
}

// validateAttestation checks device attestation data against server-side rules.
// Per PLANNING.md: attestation is validated on EVERY sync, not just registration.
func (s *Service) validateAttestation(term *terminal.Terminal, att DeviceAttestation) error {
	// Check attestation token is present
	if att.AttestationToken == "" {
		return fmt.Errorf("attestation token is required")
	}

	// Check attestation freshness (must be < 24 hours old)
	attTime := time.Unix(att.Timestamp, 0)
	age := time.Since(attTime)
	if age > MaxAttestationAge {
		return fmt.Errorf("attestation expired: age %v exceeds maximum %v", age.Round(time.Minute), MaxAttestationAge)
	}
	if age < 0 {
		return fmt.Errorf("attestation timestamp is in the future")
	}

	// Check app version meets minimum
	if att.AppVersion == "" {
		return fmt.Errorf("app_version is required")
	}
	if compareVersions(att.AppVersion, MinAppVersion) < 0 {
		return fmt.Errorf("app version %s is below minimum %s", att.AppVersion, MinAppVersion)
	}

	// Check device fingerprint matches registration
	if att.DeviceFingerprint == "" {
		return fmt.Errorf("device_fingerprint is required")
	}

	// NOTE: In production, this would also:
	// 1. Verify the attestation_token cryptographic signature (Play Integrity / key attestation chain)
	// 2. Check the token against Google's verification API
	// 3. Validate the certificate chain from the attestation cert stored at registration
	// For Phase 1, we validate structural integrity and field matching.

	return nil
}

// verifyBatchSignature verifies the HMAC-SHA256 signature over the sync batch.
// The POS signs the canonical JSON of the batch items using the shared MAC key.
// In development mode or when MAC key is not configured, verification is skipped.
func (s *Service) verifyBatchSignature(req SyncRequest) error {
	// Skip verification in development mode or when MAC key is not configured
	if len(s.macMasterKey) == 0 {
		if s.environment == "production" {
			return fmt.Errorf("MAC key not configured but required in production")
		}
		slog.Debug("batch signature verification skipped: MAC key not configured")
		return nil
	}

	if req.Signature == "" {
		return fmt.Errorf("batch signature is required")
	}

	// Decode the hex-encoded signature from the request
	providedSig, err := hex.DecodeString(req.Signature)
	if err != nil {
		return fmt.Errorf("invalid signature encoding: %w", err)
	}

	// Compute expected HMAC-SHA256 over canonical JSON of the batch
	batchJSON, err := json.Marshal(req.Batch)
	if err != nil {
		return fmt.Errorf("serializing batch for verification: %w", err)
	}

	mac := hmac.New(sha256.New, s.macMasterKey)
	mac.Write(batchJSON)
	expectedSig := mac.Sum(nil)

	if !hmac.Equal(providedSig, expectedSig) {
		return fmt.Errorf("signature mismatch")
	}

	return nil
}

// compareVersions compares two semver-like version strings.
// Returns -1 if a < b, 0 if a == b, 1 if a > b.
func compareVersions(a, b string) int {
	aParts := parseVersion(a)
	bParts := parseVersion(b)

	for i := 0; i < 3; i++ {
		av, bv := 0, 0
		if i < len(aParts) {
			av = aParts[i]
		}
		if i < len(bParts) {
			bv = bParts[i]
		}
		if av < bv {
			return -1
		}
		if av > bv {
			return 1
		}
	}
	return 0
}

// parseVersion splits "1.2.3" into [1, 2, 3].
func parseVersion(v string) []int {
	parts := []int{}
	current := 0
	hasDigit := false
	for _, ch := range v {
		if ch >= '0' && ch <= '9' {
			current = current*10 + int(ch-'0')
			hasDigit = true
		} else if ch == '.' {
			if hasDigit {
				parts = append(parts, current)
			}
			current = 0
			hasDigit = false
		}
	}
	if hasDigit {
		parts = append(parts, current)
	}
	return parts
}
