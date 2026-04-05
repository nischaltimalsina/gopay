package terminal

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Register creates a new terminal linked to a merchant.
func (s *Service) Register(ctx context.Context, req RegisterTerminalRequest) (*Terminal, error) {
	if req.MerchantID <= 0 {
		return nil, fmt.Errorf("merchant_id is required")
	}
	if req.DeviceID == "" {
		return nil, fmt.Errorf("device_id is required")
	}

	t := &Terminal{
		MerchantID: req.MerchantID,
		DeviceID:   req.DeviceID,
		Status:     StatusActive,
	}
	if req.AttestationCert != "" {
		t.AttestationCert = &req.AttestationCert
	}

	if err := s.repo.Create(ctx, t); err != nil {
		return nil, fmt.Errorf("registering terminal: %w", err)
	}

	slog.Info("terminal registered",
		"id", t.ID,
		"device_id", t.DeviceID,
		"merchant_id", t.MerchantID)
	return t, nil
}

// GetByID returns a terminal by database ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*Terminal, error) {
	return s.repo.GetByID(ctx, id)
}

// GetByDeviceID returns a terminal by its unique device ID.
func (s *Service) GetByDeviceID(ctx context.Context, deviceID string) (*Terminal, error) {
	return s.repo.GetByDeviceID(ctx, deviceID)
}

// ListByMerchant returns all terminals for a merchant.
func (s *Service) ListByMerchant(ctx context.Context, merchantID int64) ([]Terminal, error) {
	return s.repo.ListByMerchant(ctx, merchantID)
}

// UpdateStatus changes the terminal status (active/suspended/revoked).
func (s *Service) UpdateStatus(ctx context.Context, id int64, status string) error {
	switch status {
	case StatusActive, StatusSuspended, StatusRevoked:
	default:
		return fmt.Errorf("invalid terminal status: %s", status)
	}
	return s.repo.UpdateStatus(ctx, id, status)
}

// RecordSync updates the last sync timestamp for a terminal.
func (s *Service) RecordSync(ctx context.Context, id int64) error {
	return s.repo.UpdateLastSync(ctx, id)
}

// UpdateAttestation records a fresh attestation check.
func (s *Service) UpdateAttestation(ctx context.Context, id int64, cert string, expiresAt time.Time) error {
	return s.repo.UpdateAttestation(ctx, id, cert, expiresAt)
}
