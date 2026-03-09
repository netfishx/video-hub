// Package loginlog handles login log recording and querying.
package loginlog

import (
	"context"

	"github.com/ethanwang/video-hub/internal/db"
)

// Service handles login log operations.
type Service struct {
	q *db.Queries
}

// NewService creates a new loginlog Service.
func NewService(q *db.Queries) *Service {
	return &Service{q: q}
}

// Record creates a login log entry.
func (s *Service) Record(ctx context.Context, params db.CreateLoginLogParams) error {
	return s.q.CreateLoginLog(ctx, params)
}
