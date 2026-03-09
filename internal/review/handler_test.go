package review

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ethanwang/video-hub/internal/auth"
	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/middleware"
	"github.com/ethanwang/video-hub/pkg/response"
)

func newTestHandler(q *fakeQuerier) *Handler {
	svc := newTestService(q)
	return NewHandler(svc)
}

func withChiParam(r *http.Request, key, val string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, val)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func withClaims(r *http.Request, userID int64, username string) *http.Request {
	return middleware.SetClaims(r, &auth.Claims{UserID: userID, Username: username})
}

func TestHandler_ListPending(t *testing.T) {
	q := &fakeQuerier{
		pendingRows: []db.ListPendingVideosRow{
			{ID: 1, Title: "Video 1", CreatorName: "creator1"},
		},
		pendingCount: 1,
	}
	h := newTestHandler(q)

	req := httptest.NewRequest(http.MethodGet, "/tasks?page=1&page_size=10", nil)
	rec := httptest.NewRecorder()

	h.ListPending(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}

func TestHandler_GetDetail(t *testing.T) {
	q := &fakeQuerier{
		video:         db.Video{ID: 1, Title: "Test", Status: 1, CreatorID: 10},
		creator:       db.Creator{ID: 10, Nickname: "Alice"},
		reviewRecords: []db.ListReviewRecordsByVideoIDRow{},
	}
	h := newTestHandler(q)

	req := httptest.NewRequest(http.MethodGet, "/tasks/1", nil)
	req = withChiParam(req, "id", "1")
	rec := httptest.NewRecorder()

	h.GetDetail(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}

func TestHandler_Review_Approve(t *testing.T) {
	q := &fakeQuerier{
		video: db.Video{ID: 1, Status: 1, CreatorID: 10},
	}
	h := newTestHandler(q)

	body, _ := json.Marshal(Request{Action: "approve"})
	req := httptest.NewRequest(http.MethodPost, "/tasks/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = withChiParam(req, "id", "1")
	req = withClaims(req, 99, "reviewer1")
	rec := httptest.NewRecorder()

	h.Review(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}

func TestHandler_Review_RejectWithoutReason(t *testing.T) {
	q := &fakeQuerier{
		video: db.Video{ID: 1, Status: 1},
	}
	h := newTestHandler(q)

	body, _ := json.Marshal(Request{Action: "reject"})
	req := httptest.NewRequest(http.MethodPost, "/tasks/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = withChiParam(req, "id", "1")
	req = withClaims(req, 99, "reviewer1")
	rec := httptest.NewRecorder()

	h.Review(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_Review_InvalidID(t *testing.T) {
	q := &fakeQuerier{}
	h := newTestHandler(q)

	body, _ := json.Marshal(Request{Action: "approve"})
	req := httptest.NewRequest(http.MethodPost, "/tasks/abc", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = withChiParam(req, "id", "abc")
	req = withClaims(req, 99, "reviewer1")
	rec := httptest.NewRecorder()

	h.Review(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_Review_NoClaims(t *testing.T) {
	q := &fakeQuerier{}
	h := newTestHandler(q)

	body, _ := json.Marshal(Request{Action: "approve"})
	req := httptest.NewRequest(http.MethodPost, "/tasks/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = withChiParam(req, "id", "1")
	rec := httptest.NewRecorder()

	h.Review(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestHandler_Routes(t *testing.T) {
	q := &fakeQuerier{}
	h := newTestHandler(q)

	router := h.Routes()
	assert.NotNil(t, router)
}
