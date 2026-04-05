package terminal

import "time"

// Terminal represents a POS device registered with the system.
type Terminal struct {
	ID                    int64      `json:"id"`
	MerchantID            int64      `json:"merchant_id"`
	DeviceID              string     `json:"device_id"`
	AttestationCert       *string    `json:"attestation_cert,omitempty"`
	AttestationExpiresAt  *time.Time `json:"attestation_expires_at,omitempty"`
	LastAttestationCheck  *time.Time `json:"last_attestation_check,omitempty"`
	Status                string     `json:"status"`
	RegisteredAt          time.Time  `json:"registered_at"`
	LastSyncAt            *time.Time `json:"last_sync_at,omitempty"`
}

// Terminal statuses
const (
	StatusActive    = "active"
	StatusSuspended = "suspended"
	StatusRevoked   = "revoked"
)

// RegisterTerminalRequest is used to register a new POS terminal.
type RegisterTerminalRequest struct {
	MerchantID      int64  `json:"merchant_id"`
	DeviceID        string `json:"device_id"`
	AttestationCert string `json:"attestation_cert,omitempty"`
}

// UpdateTerminalRequest for updating terminal fields.
type UpdateTerminalRequest struct {
	Status          *string `json:"status,omitempty"`
	AttestationCert *string `json:"attestation_cert,omitempty"`
}
