package middleware

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/internal/oplog"
	"github.com/ethanwang/video-hub/pkg/httputil"
)

const maxBodyCapture = 4096 // 4KB limit for captured request body

// responseRecorder wraps http.ResponseWriter to capture the status code.
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *responseRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

// OpLog returns middleware that records operation logs for mutating requests (POST, PUT, DELETE).
// GET requests are skipped.
func OpLog(svc *oplog.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip read-only requests.
			if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			start := time.Now()

			// Capture request body (up to 4KB), then restore it.
			var body string
			if r.Body != nil {
				raw, err := io.ReadAll(io.LimitReader(r.Body, maxBodyCapture))
				if err == nil {
					body = string(raw)
				}
				// Restore body so downstream handlers can read it.
				remaining, _ := io.ReadAll(r.Body)
				_ = r.Body.Close()
				r.Body = io.NopCloser(bytes.NewReader(append(raw, remaining...)))
			}

			rec := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(rec, r)

			duration := time.Since(start)

			claims := GetClaims(r)
			var userID int64
			var username string
			if claims != nil {
				userID = claims.UserID
				username = claims.Username
			}

			entry := db.CreateOpLogParams{
				UserID:      userID,
				Username:    username,
				Nickname:    username, // Claims does not carry nickname; use username as fallback
				Module:      "",
				Action:      r.Method,
				Method:      r.Method,
				Path:        r.URL.Path,
				Ip:          httputil.RemoteIP(r),
				UserAgent:   r.UserAgent(),
				RequestBody: body,
				StatusCode:  int32(rec.statusCode),
				DurationMs:  int32(duration.Milliseconds()),
			}

			svc.Record(entry)
		})
	}
}
