package e2e

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ethanwang/video-hub/pkg/response"
)

func TestLoginFlow(t *testing.T) {
	t.Run("successful login returns token", func(t *testing.T) {
		token := login(t)
		assert.NotEmpty(t, token)
	})

	t.Run("wrong password returns 401", func(t *testing.T) {
		body := `{"username":"admin","password":"wrongpassword"}`
		resp, err := http.Post(testServer.URL+"/api/v1/auth/login", "application/json", strings.NewReader(body))
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("authenticated user can access protected routes", func(t *testing.T) {
		token := login(t)

		// GET /users should work with super_admin
		resp := authGet(t, token, "/api/v1/users")
		defer func() { _ = resp.Body.Close() }()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var r response.R
		b, _ := io.ReadAll(resp.Body)
		require.NoError(t, json.Unmarshal(b, &r))
		assert.Equal(t, 0, r.Code)
	})

	t.Run("unauthenticated request returns 401", func(t *testing.T) {
		resp, err := http.Get(testServer.URL + "/api/v1/users")
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("access menus returns tree", func(t *testing.T) {
		token := login(t)

		resp := authGet(t, token, "/api/v1/menus")
		defer func() { _ = resp.Body.Close() }()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var r response.R
		b, _ := io.ReadAll(resp.Body)
		require.NoError(t, json.Unmarshal(b, &r))
		assert.Equal(t, 0, r.Code)
		// Data should be an array (menu tree)
		_, ok := r.Data.([]any)
		assert.True(t, ok, "expected array, got %T", r.Data)
	})
}
