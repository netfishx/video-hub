package auth

import (
	"net/http"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/ethanwang/video-hub/pkg/httputil"
)

var errcodeBadRequest = errcode.ErrBadRequest

func (h *Handler) recordLogin(r *http.Request, username string, status int16, message string) {
	_ = h.loginLog.Record(r.Context(), db.CreateLoginLogParams{
		Username:  username,
		Ip:        httputil.RemoteIP(r),
		UserAgent: r.UserAgent(),
		Status:    status,
		Message:   message,
	})
}
