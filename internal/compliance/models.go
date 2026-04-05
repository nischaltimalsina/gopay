package compliance

import "time"

// Snapshot represents a point-in-time check of the float invariant.
type Snapshot struct {
	ID               int64     `json:"id"`
	SnapshotDate     time.Time `json:"snapshot_date"`
	TotalCardBalance int64     `json:"total_card_balance"`
	SystemReserve    int64     `json:"system_reserve"`
	EscrowBalance    int64     `json:"escrow_balance"`
	ClearingBalance  int64     `json:"clearing_balance"`
	Difference       int64     `json:"difference"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}

// Snapshot statuses
const (
	StatusOK       = "ok"
	StatusAlert    = "alert"
	StatusCritical = "critical"
)
