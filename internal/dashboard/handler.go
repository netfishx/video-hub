package dashboard

import (
	"log/slog"
	"net/http"

	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/ethanwang/video-hub/pkg/httputil"
	"github.com/ethanwang/video-hub/pkg/response"
)

// Handler handles HTTP requests for the dashboard.
type Handler struct {
	svc *Service
}

// NewHandler creates a new dashboard Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Stats returns today's review statistics.
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.svc.GetStats(r.Context())
	if err != nil {
		slog.Error("failed to get dashboard stats", "error", err)
		response.FromError(w, errcode.ErrInternal)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(stats))
}
