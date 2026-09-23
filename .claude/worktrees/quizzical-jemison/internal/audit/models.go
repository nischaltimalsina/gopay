package audit

import "time"

type Entry struct {
	ID           int64          `json:"id"`
	Actor        string         `json:"actor"`
	Action       string         `json:"action"`
	EntityType   string         `json:"entity_type"`
	EntityID     string         `json:"entity_id"`
	Details      map[string]any `json:"details,omitempty"`
	EntryHash    string         `json:"entry_hash,omitempty"`
	PreviousHash string         `json:"previous_hash,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
}

type RecordRequest struct {
	Actor      string         `json:"actor"`
	Action     string         `json:"action"`
	EntityType string         `json:"entity_type"`
	EntityID   string         `json:"entity_id"`
	Details    map[string]any `json:"details,omitempty"`
}

type ListFilter struct {
	EntityType string `json:"entity_type,omitempty"`
	EntityID   string `json:"entity_id,omitempty"`
	Actor      string `json:"actor,omitempty"`
	Action     string `json:"action,omitempty"`
	Limit      int    `json:"limit,omitempty"`
	Offset     int    `json:"offset,omitempty"`
}

// ChainVerifyResult is the result of a hash-chain integrity check.
type ChainVerifyResult struct {
	Valid        bool   `json:"valid"`
	EntriesChecked int  `json:"entries_checked"`
	FirstID      int64  `json:"first_id"`
	LastID       int64  `json:"last_id"`
	BrokenAtID   *int64 `json:"broken_at_id,omitempty"`
	Error        string `json:"error,omitempty"`
}
