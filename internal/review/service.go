package review

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/errcode"
)

// Querier is the subset of db.Queries used by the review service.
type Querier interface {
	ListPendingVideos(ctx context.Context, arg db.ListPendingVideosParams) ([]db.ListPendingVideosRow, error)
	CountPendingVideos(ctx context.Context) (int64, error)
	GetVideoByID(ctx context.Context, id int64) (db.Video, error)
	GetCreatorByID(ctx context.Context, id int64) (db.Creator, error)
	ListReviewRecordsByVideoID(ctx context.Context, videoID int64) ([]db.ListReviewRecordsByVideoIDRow, error)
	CreateReviewRecord(ctx context.Context, arg db.CreateReviewRecordParams) (db.ReviewRecord, error)
	UpdateVideoStatus(ctx context.Context, arg db.UpdateVideoStatusParams) error
	IncrCreatorPublishedCount(ctx context.Context, id int64) error
}

// Service handles review business logic.
type Service struct {
	q      Querier
	withTx func(ctx context.Context, fn func(Querier) error) error
}

// NewService creates a new review Service.
func NewService(q Querier, pool *pgxpool.Pool) *Service {
	return &Service{
		q: q,
		withTx: func(ctx context.Context, fn func(Querier) error) error {
			return db.ExecTx(ctx, pool, func(q *db.Queries) error {
				return fn(q)
			})
		},
	}
}

// ListPending returns paginated pending-review videos.
func (s *Service) ListPending(ctx context.Context, offset, limit int) ([]db.ListPendingVideosRow, int64, error) {
	rows, err := s.q.ListPendingVideos(ctx, db.ListPendingVideosParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, errcode.ErrInternal
	}

	total, err := s.q.CountPendingVideos(ctx)
	if err != nil {
		return nil, 0, errcode.ErrInternal
	}

	return rows, total, nil
}

// GetDetail returns a full review task detail for a video.
func (s *Service) GetDetail(ctx context.Context, videoID int64) (*TaskDetail, error) {
	video, err := s.q.GetVideoByID(ctx, videoID)
	if err != nil {
		return nil, errcode.ErrVideoNotFound
	}

	creator, err := s.q.GetCreatorByID(ctx, video.CreatorID)
	if err != nil {
		return nil, errcode.ErrInternal
	}

	rows, err := s.q.ListReviewRecordsByVideoID(ctx, videoID)
	if err != nil {
		return nil, errcode.ErrInternal
	}

	records := make([]RecordInfo, len(rows))
	for i, r := range rows {
		records[i] = RecordInfo{
			ID:           r.ID,
			ReviewerName: r.ReviewerName,
			Action:       r.Action,
			Reason:       r.Reason,
			CreatedAt:    r.CreatedAt.Time,
		}
	}

	detail := &TaskDetail{
		Video: VideoInfo{
			ID:           video.ID,
			Title:        video.Title,
			Description:  video.Description,
			FileURL:      video.FileUrl,
			ThumbnailURL: video.ThumbnailUrl,
			Duration:     video.Duration,
			Tags:         video.Tags,
			Status:       video.Status,
			CreatedAt:    video.CreatedAt.Time,
		},
		Creator: CreatorInfo{
			ID:             creator.ID,
			Nickname:       creator.Nickname,
			AvatarURL:      creator.AvatarUrl,
			VideoCount:     creator.VideoCount,
			PublishedCount: creator.PublishedCount,
		},
		ReviewRecords: records,
	}

	return detail, nil
}

// Review approves or rejects a pending video inside a transaction.
func (s *Service) Review(ctx context.Context, videoID, reviewerID int64, req Request) error {
	if req.Action != "approve" && req.Action != "reject" {
		return errcode.ErrBadRequest
	}
	if req.Action == "reject" && req.Reason == "" {
		return errcode.ErrBadRequest
	}

	// Validate before entering transaction.
	video, err := s.q.GetVideoByID(ctx, videoID)
	if err != nil {
		return errcode.ErrVideoNotFound
	}
	if video.Status != 1 {
		return errcode.ErrAlreadyReviewed
	}

	var newStatus int16
	if req.Action == "approve" {
		newStatus = 2
	} else {
		newStatus = 4
	}

	return s.withTx(ctx, func(q Querier) error {
		if err := q.UpdateVideoStatus(ctx, db.UpdateVideoStatusParams{
			ID:     videoID,
			Status: newStatus,
		}); err != nil {
			return errcode.ErrInternal
		}

		if _, err := q.CreateReviewRecord(ctx, db.CreateReviewRecordParams{
			VideoID:    videoID,
			ReviewerID: reviewerID,
			Action:     req.Action,
			Reason:     req.Reason,
		}); err != nil {
			return errcode.ErrInternal
		}

		if req.Action == "approve" {
			if err := q.IncrCreatorPublishedCount(ctx, video.CreatorID); err != nil {
				return errcode.ErrInternal
			}
		}

		return nil
	})
}
