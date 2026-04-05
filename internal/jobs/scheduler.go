package jobs

import (
	"context"
	"database/sql"
	"hash/fnv"
	"log/slog"
	"sync"
	"time"
)

// ScheduledTask is a function that runs on a schedule.
type ScheduledTask func(ctx context.Context) error

// SchedulerEntry represents a scheduled task with its interval.
type SchedulerEntry struct {
	Name     string
	Interval time.Duration
	Timeout  time.Duration
	Task     ScheduledTask
}

// Scheduler runs periodic tasks using Go tickers. No external deps (no Redis/NATS).
// Uses PostgreSQL advisory locks to prevent duplicate execution across instances.
type Scheduler struct {
	db      *sql.DB // for advisory locks (nil = no locking)
	entries []SchedulerEntry
	stop    chan struct{}
	wg      sync.WaitGroup
}

// NewScheduler creates a scheduler without advisory lock support.
func NewScheduler() *Scheduler {
	return &Scheduler{
		stop: make(chan struct{}),
	}
}

// NewSchedulerWithDB creates a scheduler that uses PostgreSQL advisory locks
// to prevent concurrent execution of the same task across multiple instances.
func NewSchedulerWithDB(db *sql.DB) *Scheduler {
	return &Scheduler{
		db:   db,
		stop: make(chan struct{}),
	}
}

// Register adds a scheduled task with a per-task timeout.
func (s *Scheduler) Register(name string, interval, timeout time.Duration, task ScheduledTask) {
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	s.entries = append(s.entries, SchedulerEntry{
		Name:     name,
		Interval: interval,
		Timeout:  timeout,
		Task:     task,
	})
}

// Start begins all scheduled tasks in background goroutines.
func (s *Scheduler) Start() {
	for _, entry := range s.entries {
		s.wg.Add(1)
		go s.run(entry)
	}
	slog.Info("job scheduler started", "tasks", len(s.entries))
}

// Stop gracefully stops all scheduled tasks.
func (s *Scheduler) Stop() {
	close(s.stop)
	s.wg.Wait()
	slog.Info("job scheduler stopped")
}

// advisoryLockID generates a stable int64 lock ID from the task name using FNV hash.
func advisoryLockID(name string) int64 {
	h := fnv.New64a()
	h.Write([]byte("gopay_scheduler:" + name))
	return int64(h.Sum64())
}

// tryAdvisoryLock attempts to acquire a PostgreSQL advisory lock.
// Returns true if acquired, false if another instance holds the lock.
func (s *Scheduler) tryAdvisoryLock(ctx context.Context, lockID int64) (bool, error) {
	if s.db == nil {
		return true, nil // No DB = no locking, always proceed
	}
	var acquired bool
	err := s.db.QueryRowContext(ctx, `SELECT pg_try_advisory_lock($1)`, lockID).Scan(&acquired)
	if err != nil {
		return false, err
	}
	return acquired, nil
}

// releaseAdvisoryLock releases a PostgreSQL advisory lock.
func (s *Scheduler) releaseAdvisoryLock(ctx context.Context, lockID int64) {
	if s.db == nil {
		return
	}
	_, err := s.db.ExecContext(ctx, `SELECT pg_advisory_unlock($1)`, lockID)
	if err != nil {
		slog.Warn("failed to release advisory lock", "lock_id", lockID, "error", err.Error())
	}
}

func (s *Scheduler) run(entry SchedulerEntry) {
	defer s.wg.Done()

	ticker := time.NewTicker(entry.Interval)
	defer ticker.Stop()

	lockID := advisoryLockID(entry.Name)

	slog.Info("scheduled task registered",
		"name", entry.Name,
		"interval", entry.Interval.String(),
		"timeout", entry.Timeout.String())

	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
			start := time.Now()
			ctx, cancel := context.WithTimeout(context.Background(), entry.Timeout)

			// Try to acquire advisory lock
			acquired, err := s.tryAdvisoryLock(ctx, lockID)
			if err != nil {
				slog.Warn("advisory lock check failed, proceeding anyway",
					"name", entry.Name, "error", err.Error())
				acquired = true
			}
			if !acquired {
				slog.Debug("skipping task: another instance holds the lock", "name", entry.Name)
				cancel()
				continue
			}

			slog.Info("running scheduled task", "name", entry.Name)
			if err := entry.Task(ctx); err != nil {
				slog.Error("scheduled task failed",
					"name", entry.Name,
					"duration", time.Since(start).String(),
					"error", err.Error())
			} else {
				slog.Info("scheduled task completed",
					"name", entry.Name,
					"duration", time.Since(start).String())
			}

			s.releaseAdvisoryLock(ctx, lockID)
			cancel()
		}
	}
}
