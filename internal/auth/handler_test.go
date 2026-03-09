package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/response"
	"golang.org/x/crypto/bcrypt"
)

// fakeUserQuerier is a test double for UserQuerier.
type fakeUserQuerier struct {
	user db.SysUser
	err  error
}

func (f *fakeUserQuerier) GetUserByUsername(_ context.Context, _ string) (db.SysUser, error) {
	return f.user, f.err
}

func newTestHandler(q UserQuerier) *Handler {
	jwtSvc := NewJWTService("test-secret", time.Hour)
	svc := NewService(q, jwtSvc)
	return NewHandler(svc, nil)
}

func TestHandler_Login_Success(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	require.NoError(t, err)

	q := &fakeUserQuerier{
		user: db.SysUser{
			ID:           1,
			Username:     "admin",
			PasswordHash: string(hash),
			Status:       1,
		},
	}

	h := newTestHandler(q)
	body, _ := json.Marshal(LoginRequest{Username: "admin", Password: "password123"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err = json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)

	data, ok := resp.Data.(map[string]any)
	require.True(t, ok)
	assert.NotEmpty(t, data["token"])
}

func TestHandler_Login_WrongPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("correct"), bcrypt.MinCost)
	require.NoError(t, err)

	q := &fakeUserQuerier{
		user: db.SysUser{
			ID:           1,
			Username:     "admin",
			PasswordHash: string(hash),
			Status:       1,
		},
	}

	h := newTestHandler(q)
	body, _ := json.Marshal(LoginRequest{Username: "admin", Password: "wrong"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestHandler_Login_UserNotFound(t *testing.T) {
	q := &fakeUserQuerier{
		err: errors.New("no rows in result set"),
	}

	h := newTestHandler(q)
	body, _ := json.Marshal(LoginRequest{Username: "nonexistent", Password: "password"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}
