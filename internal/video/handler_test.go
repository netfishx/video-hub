package video

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/response"
)

// fakePresigner is a test double for Presigner.
type fakePresigner struct {
	uploadURL string
	fileURL   string
	err       error
}

func (f *fakePresigner) GeneratePresignURL(_, _ string) (string, string, error) {
	return f.uploadURL, f.fileURL, f.err
}

// fakeQuerier is a test double for Querier.
type fakeQuerier struct {
	video          db.Video
	videoErr       error
	listRows       []db.ListVideosRow
	listErr        error
	listByStatus   []db.ListVideosByStatusRow
	listByStatErr  error
	count          int64
	countErr       error
	countByStatus  int64
	countByStatErr error
	createVideo    db.Video
	createErr      error
	updateErr      error
	incrErr        error
}

func (f *fakeQuerier) GetVideoByID(_ context.Context, _ int64) (db.Video, error) {
	return f.video, f.videoErr
}

func (f *fakeQuerier) ListVideos(_ context.Context, _ db.ListVideosParams) ([]db.ListVideosRow, error) {
	return f.listRows, f.listErr
}

func (f *fakeQuerier) ListVideosByStatus(_ context.Context, _ db.ListVideosByStatusParams) ([]db.ListVideosByStatusRow, error) {
	return f.listByStatus, f.listByStatErr
}

func (f *fakeQuerier) CountVideos(_ context.Context) (int64, error) {
	return f.count, f.countErr
}

func (f *fakeQuerier) CountVideosByStatus(_ context.Context, _ int16) (int64, error) {
	return f.countByStatus, f.countByStatErr
}

func (f *fakeQuerier) CreateVideo(_ context.Context, _ db.CreateVideoParams) (db.Video, error) {
	return f.createVideo, f.createErr
}

func (f *fakeQuerier) UpdateVideoStatus(_ context.Context, _ db.UpdateVideoStatusParams) error {
	return f.updateErr
}

func (f *fakeQuerier) IncrCreatorVideoCount(_ context.Context, _ int64) error {
	return f.incrErr
}

func newTestHandler(q Querier, p Presigner) *Handler {
	svc := NewService(q, p)
	return NewHandler(svc)
}

func TestHandler_GenerateUploadURL(t *testing.T) {
	q := &fakeQuerier{}
	p := &fakePresigner{
		uploadURL: "https://s3.example.com/presigned",
		fileURL:   "https://s3.example.com/videos/source/1/uuid/test.mp4",
	}
	h := newTestHandler(q, p)

	body, _ := json.Marshal(UploadURLRequest{
		FileName:    "test.mp4",
		ContentType: "video/mp4",
		CreatorID:   1,
	})
	req := httptest.NewRequest(http.MethodPost, "/upload-url", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.GenerateUploadURL(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)

	data, ok := resp.Data.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "https://s3.example.com/presigned", data["upload_url"])
	assert.NotEmpty(t, data["s3_key"])
}

func TestHandler_ConfirmUpload(t *testing.T) {
	q := &fakeQuerier{
		createVideo: db.Video{
			ID:       1,
			S3Key:    "videos/source/1/uuid/test.mp4",
			FileName: "test.mp4",
			Status:   1,
		},
	}
	p := &fakePresigner{}
	h := newTestHandler(q, p)

	body, _ := json.Marshal(ConfirmUploadRequest{
		S3Key:     "videos/source/1/uuid/test.mp4",
		FileURL:   "http://localhost:9000/videos/videos/source/1/uuid/test.mp4",
		FileName:  "test.mp4",
		FileSize:  1024,
		MimeType:  "video/mp4",
		Title:     "Test Video",
		CreatorID: 1,
	})
	req := httptest.NewRequest(http.MethodPost, "/confirm", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ConfirmUpload(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}

func TestHandler_List(t *testing.T) {
	q := &fakeQuerier{
		listRows: []db.ListVideosRow{
			{ID: 1, Title: "Video 1", CreatorName: "creator1"},
			{ID: 2, Title: "Video 2", CreatorName: "creator2"},
		},
		count: 2,
	}
	p := &fakePresigner{}
	h := newTestHandler(q, p)

	req := httptest.NewRequest(http.MethodGet, "/?page=1&page_size=10", nil)
	rec := httptest.NewRecorder()

	h.List(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}

func TestHandler_List_WithStatus(t *testing.T) {
	q := &fakeQuerier{
		listByStatus: []db.ListVideosByStatusRow{
			{ID: 1, Title: "Video 1", Status: 1, CreatorName: "creator1"},
		},
		countByStatus: 1,
	}
	p := &fakePresigner{}
	h := newTestHandler(q, p)

	req := httptest.NewRequest(http.MethodGet, "/?page=1&page_size=10&status=1", nil)
	rec := httptest.NewRecorder()

	h.List(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}

func TestHandler_GetByID(t *testing.T) {
	q := &fakeQuerier{
		video: db.Video{
			ID:    1,
			Title: "Test Video",
		},
	}
	p := &fakePresigner{}
	h := newTestHandler(q, p)

	// Use chi router context for URL params.
	req := httptest.NewRequest(http.MethodGet, "/1", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}

func TestHandler_GetByID_NotFound(t *testing.T) {
	q := &fakeQuerier{
		videoErr: fmt.Errorf("no rows in result set"),
	}
	p := &fakePresigner{}
	h := newTestHandler(q, p)

	req := httptest.NewRequest(http.MethodGet, "/999", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "999")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestHandler_UpdateStatus(t *testing.T) {
	q := &fakeQuerier{
		video: db.Video{
			ID:     1,
			Status: 1, // pending
		},
	}
	p := &fakePresigner{}
	h := newTestHandler(q, p)

	body, _ := json.Marshal(UpdateStatusRequest{Status: 2}) // publish
	req := httptest.NewRequest(http.MethodPut, "/1/status", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.UpdateStatus(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestHandler_UpdateStatus_InvalidTransition(t *testing.T) {
	q := &fakeQuerier{
		video: db.Video{
			ID:     1,
			Status: 3, // offline — no valid transitions
		},
	}
	p := &fakePresigner{}
	h := newTestHandler(q, p)

	body, _ := json.Marshal(UpdateStatusRequest{Status: 2})
	req := httptest.NewRequest(http.MethodPut, "/1/status", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.UpdateStatus(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_UpdateStatus_InvalidID(t *testing.T) {
	q := &fakeQuerier{}
	p := &fakePresigner{}
	h := newTestHandler(q, p)

	body, _ := json.Marshal(UpdateStatusRequest{Status: 2})
	req := httptest.NewRequest(http.MethodPut, "/abc/status", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "abc")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.UpdateStatus(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_Routes(t *testing.T) {
	q := &fakeQuerier{}
	p := &fakePresigner{}
	h := newTestHandler(q, p)

	router := h.Routes()
	assert.NotNil(t, router)
}

func TestHandler_GenerateUploadURL_InvalidJSON(t *testing.T) {
	q := &fakeQuerier{}
	p := &fakePresigner{}
	h := newTestHandler(q, p)

	req := httptest.NewRequest(http.MethodPost, "/upload-url", bytes.NewReader([]byte("invalid")))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.GenerateUploadURL(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_GenerateUploadURL_PresignError(t *testing.T) {
	q := &fakeQuerier{}
	p := &fakePresigner{err: fmt.Errorf("presign failed")}
	h := newTestHandler(q, p)

	body, _ := json.Marshal(UploadURLRequest{
		FileName:    "test.mp4",
		ContentType: "video/mp4",
		CreatorID:   1,
	})
	req := httptest.NewRequest(http.MethodPost, "/upload-url", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.GenerateUploadURL(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestHandler_GetByID_ValidTimestamps(t *testing.T) {
	now := pgtype.Timestamptz{Valid: true}
	q := &fakeQuerier{
		video: db.Video{
			ID:        1,
			Title:     "Test Video",
			Status:    1,
			CreatedAt: now,
			UpdatedAt: now,
		},
	}
	p := &fakePresigner{}
	h := newTestHandler(q, p)

	req := httptest.NewRequest(http.MethodGet, "/1", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}
