package jobs

import "time"

type Job struct {
	ID          int64      `json:"id"`
	JobType     string     `json:"job_type"`
	Payload     string     `json:"payload"`
	Status      string     `json:"status"`
	Attempts    int        `json:"attempts"`
	MaxAttempts int        `json:"max_attempts"`
	LastError   *string    `json:"last_error,omitempty"`
	RunAt       time.Time  `json:"run_at"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type EnqueueRequest struct {
	JobType     string     `json:"job_type"`
	Payload     string     `json:"payload"`
	MaxAttempts int        `json:"max_attempts"`
	RunAt       *time.Time `json:"run_at,omitempty"`
}
