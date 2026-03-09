package dashboard

import (
	"context"

	"github.com/ethanwang/video-hub/internal/db"
)

// Service handles dashboard business logic.
type Service struct {
	q *db.Queries
}

// NewService creates a new dashboard Service.
func NewService(q *db.Queries) *Service {
	return &Service{q: q}
}

// GetStats returns today's review statistics and video status distribution.
func (s *Service) GetStats(ctx context.Context) (*StatsResponse, error) {
	todayPending, err := s.q.CountTodayPendingVideos(ctx)
	if err != nil {
		return nil, err
	}

	todayReviewed, err := s.q.CountTodayReviewed(ctx)
	if err != nil {
		return nil, err
	}

	todayApproved, err := s.q.CountTodayApproved(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := s.q.CountVideosByStatusGroup(ctx)
	if err != nil {
		return nil, err
	}

	statusCounts := make([]StatusCount, len(rows))
	for i, r := range rows {
		statusCounts[i] = StatusCount{Status: r.Status, Count: r.Count}
	}

	var approvalRate float64
	if todayReviewed > 0 {
		approvalRate = float64(todayApproved) / float64(todayReviewed)
	}

	return &StatsResponse{
		TodayPending:  todayPending,
		TodayReviewed: todayReviewed,
		TodayApproved: todayApproved,
		ApprovalRate:  approvalRate,
		StatusCounts:  statusCounts,
	}, nil
}
