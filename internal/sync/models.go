package sync

import "time"

// SyncRequest is the payload from POS → Server batch upload.
// Contains device attestation data and a batch of transactions.
type SyncRequest struct {
	DeviceID    string              `json:"device_id"`
	Attestation DeviceAttestation   `json:"attestation"`
	Signature   string              `json:"signature"` // Hex-encoded signature over the batch
	Batch       []SyncTransactionItem `json:"batch"`
}

// DeviceAttestation contains the POS device health attestation data.
// Server validates this on every sync — not just at registration.
type DeviceAttestation struct {
	AttestationToken string `json:"attestation_token"`
	Timestamp        int64  `json:"timestamp"`
	AppVersion       string `json:"app_version"`
	DeviceFingerprint string `json:"device_fingerprint"`
}

// SyncTransactionItem is a single transaction in a sync batch.
type SyncTransactionItem struct {
	CardUID     string `json:"card_uid"`
	Amount      int64  `json:"amount"`
	Type        string `json:"type"`
	MAC         string `json:"mac"`
	CardCounter int64  `json:"card_counter"`
	Timestamp   int64  `json:"timestamp"`
}

// SyncResponse is returned to the POS after processing a sync batch.
type SyncResponse struct {
	Accepted       int              `json:"accepted"`
	Rejected       int              `json:"rejected"`
	Duplicates     int              `json:"duplicates"`
	Errors         []SyncItemError  `json:"errors,omitempty"`
	ServerTime     time.Time        `json:"server_time"`
	TerminalID     int64            `json:"terminal_id"`
	BlacklistVersion int64          `json:"blacklist_version,omitempty"`
}

// SyncItemError describes why a specific transaction in the batch was rejected.
type SyncItemError struct {
	Index   int    `json:"index"`
	CardUID string `json:"card_uid"`
	Counter int64  `json:"counter"`
	Reason  string `json:"reason"`
}

// MerchantReceivable tracks amounts owed to a merchant (only SYNCED txns count).
type MerchantReceivable struct {
	MerchantID         int64     `json:"merchant_id"`
	TotalSyncedAmount  int64     `json:"total_synced_amount"`
	TotalSettledAmount int64     `json:"total_settled_amount"`
	PendingSyncEstimate int64    `json:"pending_sync_estimate"`
	LastUpdatedAt      time.Time `json:"last_updated_at"`
}

// Minimum app version for sync acceptance.
const MinAppVersion = "1.0.0"

// Maximum attestation age (24 hours).
const MaxAttestationAge = 24 * time.Hour
