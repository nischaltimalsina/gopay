package terminal

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Create registers a new terminal.
func (r *Repository) Create(ctx context.Context, t *Terminal) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO terminals (merchant_id, device_id, attestation_cert, status, registered_at)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id, registered_at`,
		t.MerchantID, t.DeviceID, t.AttestationCert, t.Status, time.Now().UTC()).
		Scan(&t.ID, &t.RegisteredAt)
	if err != nil {
		return fmt.Errorf("creating terminal: %w", err)
	}
	return nil
}

// GetByID retrieves a terminal by its database ID.
func (r *Repository) GetByID(ctx context.Context, id int64) (*Terminal, error) {
	var t Terminal
	err := r.db.QueryRowContext(ctx,
		`SELECT id, merchant_id, device_id, attestation_cert, attestation_expires_at,
		        last_attestation_check, status, registered_at, last_sync_at
		 FROM terminals WHERE id = $1`, id).
		Scan(&t.ID, &t.MerchantID, &t.DeviceID, &t.AttestationCert, &t.AttestationExpiresAt,
			&t.LastAttestationCheck, &t.Status, &t.RegisteredAt, &t.LastSyncAt)
	if err != nil {
		return nil, fmt.Errorf("getting terminal %d: %w", id, err)
	}
	return &t, nil
}

// GetByDeviceID retrieves a terminal by its unique device identifier.
func (r *Repository) GetByDeviceID(ctx context.Context, deviceID string) (*Terminal, error) {
	var t Terminal
	err := r.db.QueryRowContext(ctx,
		`SELECT id, merchant_id, device_id, attestation_cert, attestation_expires_at,
		        last_attestation_check, status, registered_at, last_sync_at
		 FROM terminals WHERE device_id = $1`, deviceID).
		Scan(&t.ID, &t.MerchantID, &t.DeviceID, &t.AttestationCert, &t.AttestationExpiresAt,
			&t.LastAttestationCheck, &t.Status, &t.RegisteredAt, &t.LastSyncAt)
	if err != nil {
		return nil, fmt.Errorf("getting terminal by device %s: %w", deviceID, err)
	}
	return &t, nil
}

// ListByMerchant returns all terminals for a given merchant.
func (r *Repository) ListByMerchant(ctx context.Context, merchantID int64) ([]Terminal, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, merchant_id, device_id, attestation_cert, attestation_expires_at,
		        last_attestation_check, status, registered_at, last_sync_at
		 FROM terminals WHERE merchant_id = $1 ORDER BY id`, merchantID)
	if err != nil {
		return nil, fmt.Errorf("listing terminals for merchant %d: %w", merchantID, err)
	}
	defer rows.Close()

	var terminals []Terminal
	for rows.Next() {
		var t Terminal
		if err := rows.Scan(&t.ID, &t.MerchantID, &t.DeviceID, &t.AttestationCert, &t.AttestationExpiresAt,
			&t.LastAttestationCheck, &t.Status, &t.RegisteredAt, &t.LastSyncAt); err != nil {
			return nil, fmt.Errorf("scanning terminal: %w", err)
		}
		terminals = append(terminals, t)
	}
	return terminals, rows.Err()
}

// UpdateStatus changes the terminal status.
func (r *Repository) UpdateStatus(ctx context.Context, id int64, status string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE terminals SET status = $1 WHERE id = $2`, status, id)
	if err != nil {
		return fmt.Errorf("updating terminal %d status: %w", id, err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("terminal %d not found", id)
	}
	return nil
}

// UpdateLastSync records the last sync timestamp for a terminal.
func (r *Repository) UpdateLastSync(ctx context.Context, id int64) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE terminals SET last_sync_at = $1 WHERE id = $2`, now, id)
	if err != nil {
		return fmt.Errorf("updating terminal %d last sync: %w", id, err)
	}
	return nil
}

// UpdateAttestation records a fresh attestation check for the terminal.
func (r *Repository) UpdateAttestation(ctx context.Context, id int64, cert string, expiresAt time.Time) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE terminals SET attestation_cert = $1, attestation_expires_at = $2, last_attestation_check = $3
		 WHERE id = $4`,
		cert, expiresAt, now, id)
	if err != nil {
		return fmt.Errorf("updating terminal %d attestation: %w", id, err)
	}
	return nil
}
