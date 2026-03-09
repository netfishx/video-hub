package creator

import (
	"context"
	"errors"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/jackc/pgx/v5"
)

// Service handles creator business logic.
type Service struct {
	q *db.Queries
}

// NewService creates a new creator Service.
func NewService(q *db.Queries) *Service {
	return &Service{q: q}
}

// List returns a paginated list of creators and the total count.
func (s *Service) List(ctx context.Context, offset, limit int) ([]db.Creator, int64, error) {
	creators, err := s.q.ListCreators(ctx, db.ListCreatorsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}

	total, err := s.q.CountCreators(ctx)
	if err != nil {
		return nil, 0, err
	}

	return creators, total, nil
}

// GetByID returns a single creator by ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*db.Creator, error) {
	c, err := s.q.GetCreatorByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errcode.ErrCreatorNotFound
		}
		return nil, err
	}
	return &c, nil
}

// UpdateStatus changes the status of a creator.
func (s *Service) UpdateStatus(ctx context.Context, id int64, status int16) error {
	// Verify creator exists first.
	_, err := s.q.GetCreatorByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errcode.ErrCreatorNotFound
		}
		return err
	}

	return s.q.UpdateCreatorStatus(ctx, db.UpdateCreatorStatusParams{
		ID:     id,
		Status: status,
	})
}
