package jobs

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

func (s *Service) Enqueue(ctx context.Context, req EnqueueRequest) (*Job, error) {
	if req.JobType == "" {
		return nil, fmt.Errorf("job type is required")
	}

	job, err := s.repo.Enqueue(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("enqueuing job: %w", err)
	}

	slog.Info("job enqueued", "id", job.ID, "type", job.JobType)
	return job, nil
}

func (s *Service) Dequeue(ctx context.Context, jobType string) (*Job, error) {
	return s.repo.Dequeue(ctx, jobType)
}

func (s *Service) Complete(ctx context.Context, id int64) error {
	slog.Info("job completed", "id", id)
	return s.repo.Complete(ctx, id)
}

func (s *Service) Fail(ctx context.Context, id int64, errMsg string) error {
	slog.Warn("job failed", "id", id, "error", errMsg)
	return s.repo.Fail(ctx, id, errMsg)
}

func (s *Service) ListByStatus(ctx context.Context, status string, limit int) ([]Job, error) {
	return s.repo.ListByStatus(ctx, status, limit)
}
