package blacklist

import "time"

// Entry represents a blacklisted card.
type Entry struct {
	ID            int64      `json:"id"`
	CardUID       string     `json:"card_uid"`
	Reason        string     `json:"reason"`
	BlacklistedAt time.Time  `json:"blacklisted_at"`
	BlacklistedBy string     `json:"blacklisted_by"`
	RemovedAt     *time.Time `json:"removed_at,omitempty"`
}

// BlacklistCardRequest is the payload for blacklisting a card.
type BlacklistCardRequest struct {
	CardUID  string `json:"card_uid"`
	Reason   string `json:"reason"`
	ActionBy string `json:"action_by"`
}

// UnblacklistCardRequest is the payload for removing a card from the blacklist.
type UnblacklistCardRequest struct {
	ActionBy string `json:"action_by"`
}

// VersionResponse is returned for POS blacklist version checks.
type VersionResponse struct {
	Version   int64     `json:"version"`
	Count     int64     `json:"count"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Valid blacklist reasons.
var ValidReasons = map[string]bool{
	"lost":    true,
	"stolen":  true,
	"fraud":   true,
	"expired": true,
	"damaged": true,
	"other":   true,
}
