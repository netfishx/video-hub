package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ethanwang/video-hub/pkg/response"
)

func TestReviewFlow(t *testing.T) {
	token := login(t)

	t.Run("pending videos appear in review queue", func(t *testing.T) {
		resp := authGet(t, token, "/api/v1/review/tasks")
		defer func() { _ = resp.Body.Close() }()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var r response.R
		b, _ := io.ReadAll(resp.Body)
		require.NoError(t, json.Unmarshal(b, &r))
		assert.Equal(t, 0, r.Code)

		// Should have pending videos from seed data
		data, ok := r.Data.(map[string]any)
		require.True(t, ok)
		items, ok := data["items"].([]any)
		require.True(t, ok)
		assert.GreaterOrEqual(t, len(items), 1, "should have at least 1 pending video")
	})

	t.Run("approve a pending video", func(t *testing.T) {
		// Get first pending video ID from review queue
		resp := authGet(t, token, "/api/v1/review/tasks")
		defer func() { _ = resp.Body.Close() }()

		var r response.R
		b, _ := io.ReadAll(resp.Body)
		require.NoError(t, json.Unmarshal(b, &r))

		data := r.Data.(map[string]any)
		items := data["items"].([]any)
		require.NotEmpty(t, items)

		firstVideo := items[0].(map[string]any)
		videoID := int64(firstVideo["id"].(float64))

		// Approve the video
		approveResp := authPost(t, token, fmt.Sprintf("/api/v1/review/tasks/%d", videoID), `{"action":"approve"}`)
		defer func() { _ = approveResp.Body.Close() }()
		assert.Equal(t, http.StatusOK, approveResp.StatusCode)

		// Verify video status is now 2 (published)
		videoResp := authGet(t, token, fmt.Sprintf("/api/v1/videos/%d", videoID))
		defer func() { _ = videoResp.Body.Close() }()
		assert.Equal(t, http.StatusOK, videoResp.StatusCode)

		var vr response.R
		vb, _ := io.ReadAll(videoResp.Body)
		require.NoError(t, json.Unmarshal(vb, &vr))
		videoData := vr.Data.(map[string]any)
		assert.Equal(t, float64(2), videoData["status"], "video should be published (status=2)")
	})

	t.Run("dashboard stats returns data", func(t *testing.T) {
		resp := authGet(t, token, "/api/v1/dashboard/stats")
		defer func() { _ = resp.Body.Close() }()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var r response.R
		b, _ := io.ReadAll(resp.Body)
		require.NoError(t, json.Unmarshal(b, &r))
		assert.Equal(t, 0, r.Code)
	})
}
