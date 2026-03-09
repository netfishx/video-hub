package review

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/errcode"
)

// fakeQuerier is a test double for Querier.
type fakeQuerier struct {
	video            db.Video
	videoErr         error
	creator          db.Creator
	creatorErr       error
	pendingRows      []db.ListPendingVideosRow
	pendingErr       error
	pendingCount     int64
	pendingCountErr  error
	reviewRecords    []db.ListReviewRecordsByVideoIDRow
	reviewRecordsErr error
	createdRecord    db.ReviewRecord
	createRecordErr  error
	updateStatusErr  error
	incrErr          error

	// captured calls
	updatedStatus *db.UpdateVideoStatusParams
	createdParams *db.CreateReviewRecordParams
	incrCalled    bool
}

func (f *fakeQuerier) ListPendingVideos(_ context.Context, _ db.ListPendingVideosParams) ([]db.ListPendingVideosRow, error) {
	return f.pendingRows, f.pendingErr
}

func (f *fakeQuerier) CountPendingVideos(_ context.Context) (int64, error) {
	return f.pendingCount, f.pendingCountErr
}

func (f *fakeQuerier) GetVideoByID(_ context.Context, _ int64) (db.Video, error) {
	return f.video, f.videoErr
}

func (f *fakeQuerier) GetCreatorByID(_ context.Context, _ int64) (db.Creator, error) {
	return f.creator, f.creatorErr
}

func (f *fakeQuerier) ListReviewRecordsByVideoID(_ context.Context, _ int64) ([]db.ListReviewRecordsByVideoIDRow, error) {
	return f.reviewRecords, f.reviewRecordsErr
}

func (f *fakeQuerier) CreateReviewRecord(_ context.Context, arg db.CreateReviewRecordParams) (db.ReviewRecord, error) {
	f.createdParams = &arg
	return f.createdRecord, f.createRecordErr
}

func (f *fakeQuerier) UpdateVideoStatus(_ context.Context, arg db.UpdateVideoStatusParams) error {
	f.updatedStatus = &arg
	return f.updateStatusErr
}

func (f *fakeQuerier) IncrCreatorPublishedCount(_ context.Context, _ int64) error {
	f.incrCalled = true
	return f.incrErr
}

func newTestService(q *fakeQuerier) *Service {
	return &Service{
		q: q,
		withTx: func(_ context.Context, fn func(Querier) error) error {
			return fn(q)
		},
	}
}

func TestReview_Approve(t *testing.T) {
	q := &fakeQuerier{
		video: db.Video{ID: 1, Status: 1, CreatorID: 10},
	}
	svc := newTestService(q)

	err := svc.Review(context.Background(), 1, 99, Request{Action: "approve"})

	assert.NoError(t, err)
	assert.NotNil(t, q.updatedStatus)
	assert.Equal(t, int16(2), q.updatedStatus.Status)
	assert.NotNil(t, q.createdParams)
	assert.Equal(t, "approve", q.createdParams.Action)
	assert.Equal(t, int64(99), q.createdParams.ReviewerID)
	assert.True(t, q.incrCalled)
}

func TestReview_Reject(t *testing.T) {
	q := &fakeQuerier{
		video: db.Video{ID: 1, Status: 1, CreatorID: 10},
	}
	svc := newTestService(q)

	err := svc.Review(context.Background(), 1, 99, Request{Action: "reject", Reason: "low quality"})

	assert.NoError(t, err)
	assert.NotNil(t, q.updatedStatus)
	assert.Equal(t, int16(4), q.updatedStatus.Status)
	assert.NotNil(t, q.createdParams)
	assert.Equal(t, "reject", q.createdParams.Action)
	assert.Equal(t, "low quality", q.createdParams.Reason)
	assert.False(t, q.incrCalled)
}

func TestReview_RejectWithoutReason(t *testing.T) {
	q := &fakeQuerier{
		video: db.Video{ID: 1, Status: 1},
	}
	svc := newTestService(q)

	err := svc.Review(context.Background(), 1, 99, Request{Action: "reject"})

	assert.ErrorIs(t, err, errcode.ErrBadRequest)
}

func TestReview_AlreadyReviewed(t *testing.T) {
	q := &fakeQuerier{
		video: db.Video{ID: 1, Status: 2}, // already published
	}
	svc := newTestService(q)

	err := svc.Review(context.Background(), 1, 99, Request{Action: "approve"})

	assert.ErrorIs(t, err, errcode.ErrAlreadyReviewed)
}

func TestReview_InvalidAction(t *testing.T) {
	q := &fakeQuerier{}
	svc := newTestService(q)

	err := svc.Review(context.Background(), 1, 99, Request{Action: "delete"})

	assert.ErrorIs(t, err, errcode.ErrBadRequest)
}

func TestReview_VideoNotFound(t *testing.T) {
	q := &fakeQuerier{
		videoErr: fmt.Errorf("no rows in result set"),
	}
	svc := newTestService(q)

	err := svc.Review(context.Background(), 999, 99, Request{Action: "approve"})

	assert.ErrorIs(t, err, errcode.ErrVideoNotFound)
}

func TestListPending(t *testing.T) {
	q := &fakeQuerier{
		pendingRows: []db.ListPendingVideosRow{
			{ID: 1, Title: "Video 1", CreatorName: "creator1"},
		},
		pendingCount: 1,
	}
	svc := newTestService(q)

	rows, total, err := svc.ListPending(context.Background(), 0, 20)

	assert.NoError(t, err)
	assert.Len(t, rows, 1)
	assert.Equal(t, int64(1), total)
}

func TestGetDetail(t *testing.T) {
	q := &fakeQuerier{
		video:   db.Video{ID: 1, Title: "Test", Status: 1, CreatorID: 10, CreatedAt: pgtype.Timestamptz{Valid: true}},
		creator: db.Creator{ID: 10, Nickname: "Alice", VideoCount: 5, PublishedCount: 3},
		reviewRecords: []db.ListReviewRecordsByVideoIDRow{
			{ID: 1, ReviewerName: "admin", Action: "reject", Reason: "bad", CreatedAt: pgtype.Timestamptz{Valid: true}},
		},
	}
	svc := newTestService(q)

	detail, err := svc.GetDetail(context.Background(), 1)

	assert.NoError(t, err)
	assert.Equal(t, int64(1), detail.Video.ID)
	assert.Equal(t, "Alice", detail.Creator.Nickname)
	assert.Len(t, detail.ReviewRecords, 1)
	assert.Equal(t, "reject", detail.ReviewRecords[0].Action)
}

func TestGetDetail_VideoNotFound(t *testing.T) {
	q := &fakeQuerier{
		videoErr: fmt.Errorf("no rows"),
	}
	svc := newTestService(q)

	_, err := svc.GetDetail(context.Background(), 999)

	assert.ErrorIs(t, err, errcode.ErrVideoNotFound)
}
