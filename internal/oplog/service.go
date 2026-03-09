package oplog

import (
	"context"
	"log/slog"
	"time"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/worker"
)

// Service manages async operation log recording.
type Service struct {
	q *db.Queries
	w *worker.Worker[db.CreateOpLogParams]
}

// NewService creates an oplog Service with a background batch worker.
func NewService(q *db.Queries) *Service {
	s := &Service{q: q}
	s.w = worker.New[db.CreateOpLogParams](256, 50, 5*time.Second, s.handleBatch)
	return s
}

// Start begins the background worker goroutine.
func (s *Service) Start(ctx context.Context) {
	s.w.Start(ctx)
}

// Done signals the worker to shut down and waits for it to drain.
func (s *Service) Done() <-chan struct{} {
	return s.w.Done()
}

// Record submits an operation log entry to the async worker.
func (s *Service) Record(entry db.CreateOpLogParams) {
	s.w.Submit(entry)
}

func (s *Service) handleBatch(batch []db.CreateOpLogParams) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, entry := range batch {
		if err := s.q.CreateOpLog(ctx, entry); err != nil {
			slog.Error("failed to create oplog entry",
				"user_id", entry.UserID,
				"path", entry.Path,
				"error", err,
			)
		}
	}
}
