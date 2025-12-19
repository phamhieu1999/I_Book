package job

import (
	"context"
	"time"

	"go.uber.org/zap"
)

// Job represents a background job
type Job interface {
	Name() string
	Run(ctx context.Context) error
	Schedule() time.Duration
}

// Scheduler manages and runs background jobs
type Scheduler struct {
	jobs  []Job
	logger *zap.Logger
}

func NewScheduler(logger *zap.Logger) *Scheduler {
	return &Scheduler{
		jobs:   make([]Job, 0),
		logger: logger,
	}
}

func (s *Scheduler) Register(job Job) {
	s.jobs = append(s.jobs, job)
}

func (s *Scheduler) Start(ctx context.Context) {
	for _, job := range s.jobs {
		go s.runJob(ctx, job)
	}
}

func (s *Scheduler) runJob(ctx context.Context, job Job) {
	ticker := time.NewTicker(job.Schedule())
	defer ticker.Stop()

	// Run immediately on start
	if err := job.Run(ctx); err != nil {
		s.logger.Error("job failed",
			zap.String("job", job.Name()),
			zap.Error(err),
		)
	}

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("job stopped", zap.String("job", job.Name()))
			return
		case <-ticker.C:
			if err := job.Run(ctx); err != nil {
				s.logger.Error("job failed",
					zap.String("job", job.Name()),
					zap.Error(err),
				)
			} else {
				s.logger.Info("job completed", zap.String("job", job.Name()))
			}
		}
	}
}

