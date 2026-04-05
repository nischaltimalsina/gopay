package blacklist

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/doqett/go-payment/internal/cache"
	cardpkg "github.com/doqett/go-payment/internal/card"
)

type Service struct {
	repo    *Repository
	cardSvc *cardpkg.Service
	cache   *cache.Client // nil = no caching
}

func NewService(repo *Repository, cardSvc *cardpkg.Service) *Service {
	return &Service{repo: repo, cardSvc: cardSvc}
}

// SetCache enables Redis cache for hot-path lookups.
func (s *Service) SetCache(c *cache.Client) {
	s.cache = c
}

// BlacklistCard adds a card to the blacklist and updates the card status.
func (s *Service) BlacklistCard(ctx context.Context, req BlacklistCardRequest) (*Entry, error) {
	if req.CardUID == "" {
		return nil, fmt.Errorf("card_uid is required")
	}
	if req.Reason == "" {
		return nil, fmt.Errorf("reason is required")
	}
	if !ValidReasons[req.Reason] {
		return nil, fmt.Errorf("invalid reason: %s", req.Reason)
	}
	if req.ActionBy == "" {
		return nil, fmt.Errorf("action_by is required")
	}

	// Check card exists and is not already blacklisted
	card, err := s.cardSvc.GetByUID(ctx, req.CardUID)
	if err != nil {
		return nil, fmt.Errorf("card not found: %w", err)
	}
	if card.Status == cardpkg.StatusBlacklisted {
		return nil, fmt.Errorf("card %s is already blacklisted", req.CardUID)
	}

	// Add to blacklist table
	entry, err := s.repo.Add(ctx, req.CardUID, req.Reason, req.ActionBy)
	if err != nil {
		return nil, fmt.Errorf("adding to blacklist: %w", err)
	}

	// Update card status to blacklisted
	if err := s.cardSvc.UpdateStatus(ctx, req.CardUID, cardpkg.StatusBlacklisted); err != nil {
		slog.Error("blacklist entry created but card status update failed",
			"card_uid", req.CardUID,
			"error", err.Error())
	}

	// Invalidate cache so next lookup hits DB
	if s.cache != nil {
		s.cache.InvalidateBlacklist(ctx, req.CardUID)
	}

	slog.Info("card blacklisted",
		"card_uid", req.CardUID,
		"reason", req.Reason,
		"action_by", req.ActionBy,
		"blacklist_id", entry.ID)

	return entry, nil
}

// UnblacklistCard removes a card from the blacklist and reactivates it.
func (s *Service) UnblacklistCard(ctx context.Context, cardUID string, req UnblacklistCardRequest) error {
	if cardUID == "" {
		return fmt.Errorf("card_uid is required")
	}
	if req.ActionBy == "" {
		return fmt.Errorf("action_by is required")
	}

	if err := s.repo.Remove(ctx, cardUID); err != nil {
		return fmt.Errorf("removing from blacklist: %w", err)
	}

	// Reactivate card
	if err := s.cardSvc.UpdateStatus(ctx, cardUID, cardpkg.StatusActive); err != nil {
		slog.Error("blacklist removed but card status update failed",
			"card_uid", cardUID,
			"error", err.Error())
	}

	// Invalidate cache so next lookup hits DB
	if s.cache != nil {
		s.cache.InvalidateBlacklist(ctx, cardUID)
	}

	slog.Info("card unblacklisted",
		"card_uid", cardUID,
		"action_by", req.ActionBy)

	return nil
}

// ListActive returns all currently blacklisted cards.
func (s *Service) ListActive(ctx context.Context) ([]Entry, error) {
	return s.repo.ListActive(ctx)
}

// GetVersion returns the current blacklist version for POS sync.
func (s *Service) GetVersion(ctx context.Context) (*VersionResponse, error) {
	return s.repo.GetVersion(ctx)
}

// IsBlacklisted checks if a card UID is on the blacklist.
// Uses Redis cache-aside: check cache first, fall back to PostgreSQL.
func (s *Service) IsBlacklisted(ctx context.Context, cardUID string) (bool, error) {
	// Try cache first
	if s.cache != nil {
		if blacklisted, found := s.cache.GetBlacklisted(ctx, cardUID); found {
			return blacklisted, nil
		}
	}

	// Cache miss — query DB
	blacklisted, err := s.repo.IsBlacklisted(ctx, cardUID)
	if err != nil {
		return false, err
	}

	// Populate cache
	if s.cache != nil {
		s.cache.SetBlacklisted(ctx, cardUID, blacklisted)
	}

	return blacklisted, nil
}
