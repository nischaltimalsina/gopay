package jobs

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

func (r *Repository) Enqueue(ctx context.Context, req EnqueueRequest) (*Job, error) {
	maxAttempts := req.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 3
	}
	runAt := time.Now().UTC()
	if req.RunAt != nil {
		runAt = *req.RunAt
	}

	var j Job
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO jobs (job_type, payload, max_attempts, run_at)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, job_type, payload, status, attempts, max_attempts, last_error, run_at, started_at, completed_at, created_at`,
		req.JobType, req.Payload, maxAttempts, runAt).
		Scan(&j.ID, &j.JobType, &j.Payload, &j.Status, &j.Attempts, &j.MaxAttempts,
			&j.LastError, &j.RunAt, &j.StartedAt, &j.CompletedAt, &j.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("enqueuing job: %w", err)
	}
	return &j, nil
}

func (r *Repository) Dequeue(ctx context.Context, jobType string) (*Job, error) {
	query := `UPDATE jobs SET status = 'running', started_at = NOW(), attempts = attempts + 1
		WHERE id = (
			SELECT id FROM jobs
			WHERE status = 'pending' AND run_at <= NOW()`
	args := []any{}

	if jobType != "" {
		query += ` AND job_type = $1`
		args = append(args, jobType)
	}

	query += ` ORDER BY run_at ASC
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, job_type, payload, status, attempts, max_attempts, last_error, run_at, started_at, completed_at, created_at`

	var j Job
	err := r.db.QueryRowContext(ctx, query, args...).
		Scan(&j.ID, &j.JobType, &j.Payload, &j.Status, &j.Attempts, &j.MaxAttempts,
			&j.LastError, &j.RunAt, &j.StartedAt, &j.CompletedAt, &j.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("dequeuing job: %w", err)
	}
	return &j, nil
}

func (r *Repository) Complete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE jobs SET status = 'completed', completed_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("completing job %d: %w", id, err)
	}
	return nil
}

func (r *Repository) Fail(ctx context.Context, id int64, errMsg string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE jobs SET
			status = CASE WHEN attempts >= max_attempts THEN 'failed' ELSE 'pending' END,
			last_error = $2,
			run_at = CASE WHEN attempts >= max_attempts THEN run_at
				ELSE NOW() + (attempts * interval '30 seconds') END
		 WHERE id = $1`, id, errMsg)
	if err != nil {
		return fmt.Errorf("failing job %d: %w", id, err)
	}
	return nil
}

func (r *Repository) ListByStatus(ctx context.Context, status string, limit int) ([]Job, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, job_type, payload, status, attempts, max_attempts, last_error, run_at, started_at, completed_at, created_at
		 FROM jobs WHERE status = $1 ORDER BY created_at DESC LIMIT $2`, status, limit)
	if err != nil {
		return nil, fmt.Errorf("listing jobs: %w", err)
	}
	defer rows.Close()

	var jobs []Job
	for rows.Next() {
		var j Job
		if err := rows.Scan(&j.ID, &j.JobType, &j.Payload, &j.Status, &j.Attempts, &j.MaxAttempts,
			&j.LastError, &j.RunAt, &j.StartedAt, &j.CompletedAt, &j.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning job: %w", err)
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}
