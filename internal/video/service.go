package video

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/errcode"
)

// Presigner generates presigned URLs for S3-compatible storage.
type Presigner interface {
	GeneratePresignURL(key, contentType string) (uploadURL, fileURL string, err error)
}

// Querier is the subset of db.Queries used by the video service.
type Querier interface {
	GetVideoByID(ctx context.Context, id int64) (db.Video, error)
	ListVideos(ctx context.Context, arg db.ListVideosParams) ([]db.ListVideosRow, error)
	ListVideosByStatus(ctx context.Context, arg db.ListVideosByStatusParams) ([]db.ListVideosByStatusRow, error)
	CountVideos(ctx context.Context) (int64, error)
	CountVideosByStatus(ctx context.Context, status int16) (int64, error)
	CreateVideo(ctx context.Context, arg db.CreateVideoParams) (db.Video, error)
	UpdateVideoStatus(ctx context.Context, arg db.UpdateVideoStatusParams) error
	IncrCreatorVideoCount(ctx context.Context, id int64) error
}

// Service handles video business logic.
type Service struct {
	q  Querier
	s3 Presigner
}

// NewService creates a new video Service.
func NewService(q Querier, s3 Presigner) *Service {
	return &Service{q: q, s3: s3}
}

// validTransitions defines the allowed status transitions.
// Key: current status, Value: set of valid target statuses.
// 1=pending, 2=published, 3=offline, 4=rejected
var validTransitions = map[int16]map[int16]bool{
	1: {2: true, 4: true}, // pending → published or rejected
	2: {3: true},          // published → offline
	4: {1: true},          // rejected → resubmit (pending)
}

// GenerateUploadURL creates an S3 presigned URL for video upload.
func (s *Service) GenerateUploadURL(_ context.Context, req UploadURLRequest) (*UploadURLResponse, error) {
	key := fmt.Sprintf("videos/source/%d/%s/%s", req.CreatorID, uuid.New().String(), req.FileName)

	uploadURL, fileURL, err := s.s3.GeneratePresignURL(key, req.ContentType)
	if err != nil {
		return nil, errcode.ErrPresignFailed
	}

	return &UploadURLResponse{
		UploadURL: uploadURL,
		FileURL:   fileURL,
		S3Key:     key,
	}, nil
}

// ConfirmUpload records a completed video upload in the database.
func (s *Service) ConfirmUpload(ctx context.Context, req ConfirmUploadRequest) (*db.Video, error) {
	video, err := s.q.CreateVideo(ctx, db.CreateVideoParams{
		S3Key:        req.S3Key,
		FileUrl:      req.FileURL,
		FileName:     req.FileName,
		FileSize:     req.FileSize,
		MimeType:     req.MimeType,
		Title:        req.Title,
		Description:  req.Description,
		ThumbnailUrl: req.ThumbnailURL,
		Duration:     req.Duration,
		Tags:         req.Tags,
		Status:       1, // pending review
		CreatorID:    req.CreatorID,
	})
	if err != nil {
		return nil, errcode.ErrInternal
	}

	_ = s.q.IncrCreatorVideoCount(ctx, req.CreatorID)

	return &video, nil
}

// List returns paginated videos, optionally filtered by status.
func (s *Service) List(ctx context.Context, offset, limit int, status *int16) ([]db.ListVideosRow, int64, error) {
	if status != nil {
		rows, err := s.q.ListVideosByStatus(ctx, db.ListVideosByStatusParams{
			Limit:  int32(limit),
			Offset: int32(offset),
			Status: *status,
		})
		if err != nil {
			return nil, 0, errcode.ErrInternal
		}
		total, err := s.q.CountVideosByStatus(ctx, *status)
		if err != nil {
			return nil, 0, errcode.ErrInternal
		}
		// Convert ListVideosByStatusRow to ListVideosRow (identical layout).
		items := make([]db.ListVideosRow, len(rows))
		for i, r := range rows {
			items[i] = db.ListVideosRow(r)
		}
		return items, total, nil
	}

	rows, err := s.q.ListVideos(ctx, db.ListVideosParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, errcode.ErrInternal
	}
	total, err := s.q.CountVideos(ctx)
	if err != nil {
		return nil, 0, errcode.ErrInternal
	}
	return rows, total, nil
}

// GetByID returns a single video by ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*db.Video, error) {
	video, err := s.q.GetVideoByID(ctx, id)
	if err != nil {
		return nil, errcode.ErrVideoNotFound
	}
	return &video, nil
}

// UpdateStatus changes a video's status, enforcing valid transitions.
func (s *Service) UpdateStatus(ctx context.Context, id int64, status int16) error {
	video, err := s.q.GetVideoByID(ctx, id)
	if err != nil {
		return errcode.ErrVideoNotFound
	}

	targets, ok := validTransitions[video.Status]
	if !ok || !targets[status] {
		return errcode.ErrInvalidVideoStat
	}

	if err := s.q.UpdateVideoStatus(ctx, db.UpdateVideoStatusParams{
		ID:     id,
		Status: status,
	}); err != nil {
		return errcode.ErrInternal
	}

	return nil
}
