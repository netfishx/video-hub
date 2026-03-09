package creator

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/ethanwang/video-hub/pkg/httputil"
	"github.com/ethanwang/video-hub/pkg/response"
)

// Handler handles HTTP requests for creator management.
type Handler struct {
	svc *Service
}

// NewHandler creates a new creator Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Routes returns a chi.Router with creator endpoints mounted.
func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Get("/{id}", h.GetByID)
	r.Put("/{id}/status", h.UpdateStatus)
	return r
}

// List returns a paginated list of creators.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	offset, limit := httputil.ParseOffsetPagination(r)

	creators, total, err := h.svc.List(r.Context(), offset, limit)
	if err != nil {
		slog.Error("failed to list creators", "error", err)
		response.FromError(w, errcode.ErrInternal)
		return
	}

	page := offset/limit + 1
	httputil.JSON(w, http.StatusOK, response.OK(response.NewPage(creators, total, page, limit)))
}

// GetByID returns a single creator by ID.
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	c, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(c))
}

// UpdateStatus changes the status of a creator.
func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	var req UpdateStatusRequest
	if err := httputil.Bind(r, &req); err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	if err := h.svc.UpdateStatus(r.Context(), id, req.Status); err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(nil))
}
