package user

import (
	"bytes"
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

func newTestRouter(q Querier) chi.Router {
	svc := NewService(q)
	h := NewHandler(svc)

	r := chi.NewRouter()
	r.Mount("/users", h.Routes())
	return r
}

func TestHandler_List(t *testing.T) {
	q := newFakeQuerier()
	q.users[1] = db.SysUser{ID: 1, Username: "admin"}
	q.users[2] = db.SysUser{ID: 2, Username: "user2"}

	r := newTestRouter(q)
	req := httptest.NewRequest(http.MethodGet, "/users?page=1&page_size=20", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}

func TestHandler_Create_Success(t *testing.T) {
	q := newFakeQuerier()
	r := newTestRouter(q)

	body, _ := json.Marshal(CreateUserRequest{
		Username: "newuser",
		Password: "password123",
		Nickname: "New User",
		Status:   1,
	})
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}

func TestHandler_GetByID(t *testing.T) {
	q := newFakeQuerier()
	q.users[1] = db.SysUser{ID: 1, Username: "admin"}
	q.roles[1] = []int64{1}

	r := newTestRouter(q)
	req := httptest.NewRequest(http.MethodGet, "/users/1", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}

func TestHandler_Delete_Self(t *testing.T) {
	q := newFakeQuerier()
	q.users[1] = db.SysUser{ID: 1, Username: "admin"}

	r := newTestRouter(q)
	req := httptest.NewRequest(http.MethodDelete, "/users/1", nil)
	// Set claims with UserID=1 so it's a self-delete.
	req = middleware.SetClaims(req, &auth.Claims{UserID: 1, Username: "admin"})
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_Delete_Success(t *testing.T) {
	q := newFakeQuerier()
	q.users[1] = db.SysUser{ID: 1, Username: "admin"}
	q.users[2] = db.SysUser{ID: 2, Username: "user2"}

	r := newTestRouter(q)
	req := httptest.NewRequest(http.MethodDelete, "/users/2", nil)
	req = middleware.SetClaims(req, &auth.Claims{UserID: 1, Username: "admin"})
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}
