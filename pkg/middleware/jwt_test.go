package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ethanwang/video-hub/internal/auth"
)

func TestJWTAuth_ValidToken(t *testing.T) {
	jwtSvc := auth.NewJWTService("test-secret", time.Hour)
	token, err := jwtSvc.Generate(42, "admin")
	require.NoError(t, err)

	var gotClaims *auth.Claims
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotClaims = GetClaims(r)
	})

	mw := JWTAuth(jwtSvc)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	mw(next).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	require.NotNil(t, gotClaims)
	assert.Equal(t, int64(42), gotClaims.UserID)
	assert.Equal(t, "admin", gotClaims.Username)
}

func TestJWTAuth_MissingHeader(t *testing.T) {
	jwtSvc := auth.NewJWTService("test-secret", time.Hour)
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler should not be called")
	})

	mw := JWTAuth(jwtSvc)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	mw(next).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assertErrorCode(t, rec, 1002)
}

func TestJWTAuth_InvalidToken(t *testing.T) {
	jwtSvc := auth.NewJWTService("test-secret", time.Hour)
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler should not be called")
	})

	mw := JWTAuth(jwtSvc)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	rec := httptest.NewRecorder()

	mw(next).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestJWTAuth_ExpiredToken(t *testing.T) {
	jwtSvc := auth.NewJWTService("test-secret", -time.Hour) // already expired
	token, err := jwtSvc.Generate(1, "user")
	require.NoError(t, err)

	parseSvc := auth.NewJWTService("test-secret", time.Hour) // parser with same secret
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler should not be called")
	})

	mw := JWTAuth(parseSvc)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	mw(next).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func assertErrorCode(t *testing.T, rec *httptest.ResponseRecorder, code int) {
	t.Helper()
	var resp struct {
		Code int `json:"code"`
	}
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, code, resp.Code)
}
