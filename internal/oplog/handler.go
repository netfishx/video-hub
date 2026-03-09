package oplog

import (
	"log/slog"
	"net/http"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/ethanwang/video-hub/pkg/httputil"
	"github.com/ethanwang/video-hub/pkg/response"
)

// Handler handles HTTP requests for operation logs.
type Handler struct {
	q *db.Queries
}

// NewHandler creates an oplog Handler.
func NewHandler(q *db.Queries) *Handler {
	return &Handler{q: q}
}

// List returns a paginated list of operation logs.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	offset, limit := httputil.ParseOffsetPagination(r)

	logs, err := h.q.ListOpLogs(r.Context(), db.ListOpLogsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		slog.Error("failed to list oplogs", "error", err)
		response.FromError(w, errcode.ErrInternal)
		return
	}

	total, err := h.q.CountOpLogs(r.Context())
	if err != nil {
		slog.Error("failed to count oplogs", "error", err)
		response.FromError(w, errcode.ErrInternal)
		return
	}

	page := offset/limit + 1
	httputil.JSON(w, http.StatusOK, response.OK(response.NewPage(logs, total, page, limit)))
}
