package audit

import (
	"context"
	"fmt"
	"log/slog"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Record validates and persists an audit log entry.
func (s *Service) Record(ctx context.Context, req RecordRequest) (*Entry, error) {
	if req.Actor == "" {
		return nil, fmt.Errorf("actor is required")
	}
	if req.Action == "" {
		return nil, fmt.Errorf("action is required")
	}
	if req.EntityType == "" {
		return nil, fmt.Errorf("entity_type is required")
	}
	if req.EntityID == "" {
		return nil, fmt.Errorf("entity_id is required")
	}

	entry := &Entry{
		Actor:      req.Actor,
		Action:     req.Action,
		EntityType: req.EntityType,
		EntityID:   req.EntityID,
		Details:    req.Details,
	}

	if err := s.repo.Record(ctx, entry); err != nil {
		return nil, fmt.Errorf("recording audit entry: %w", err)
	}

	slog.Info("audit entry recorded",
		"entry_id", entry.ID,
		"actor", entry.Actor,
		"action", entry.Action,
		"entity_type", entry.EntityType,
		"entity_id", entry.EntityID,
	)

	return entry, nil
}

// List returns audit entries matching the given filter.
func (s *Service) List(ctx context.Context, filter ListFilter) ([]Entry, error) {
	return s.repo.List(ctx, filter)
}

// GetByEntity returns all audit entries for a specific entity.
func (s *Service) GetByEntity(ctx context.Context, entityType, entityID string) ([]Entry, error) {
	return s.repo.GetByEntityID(ctx, entityType, entityID)
}

// VerifyChain checks the integrity of the audit log hash chain.
func (s *Service) VerifyChain(ctx context.Context, limit int) (*ChainVerifyResult, error) {
	result, err := s.repo.VerifyChain(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("verifying audit chain: %w", err)
	}

	if !result.Valid {
		slog.Warn("audit chain integrity check FAILED",
			"broken_at_id", result.BrokenAtID,
			"entries_checked", result.EntriesChecked,
			"error", result.Error)
	} else {
		slog.Info("audit chain integrity check passed",
			"entries_checked", result.EntriesChecked)
	}

	return result, nil
}
