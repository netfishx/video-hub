package review

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/ethanwang/video-hub/pkg/httputil"
	"github.com/ethanwang/video-hub/pkg/middleware"
	"github.com/ethanwang/video-hub/pkg/response"
)

// Handler handles HTTP requests for the review module.
type Handler struct {
	svc *Service
}

// NewHandler creates a new review Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Routes returns a chi.Router with review endpoints mounted.
func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/tasks", h.ListPending)
	r.Get("/tasks/{id}", h.GetDetail)
	r.Post("/tasks/{id}", h.Review)
	return r
}

// ListPending handles GET /tasks.
func (h *Handler) ListPending(w http.ResponseWriter, r *http.Request) {
	offset, limit := httputil.ParseOffsetPagination(r)

	items, total, err := h.svc.ListPending(r.Context(), offset, limit)
	if err != nil {
		response.FromServiceErr(w, err)
		return
	}

	page := offset/limit + 1
	httputil.JSON(w, http.StatusOK, response.OK(response.NewPage(items, total, page, limit)))
}

// GetDetail handles GET /tasks/{id}.
func (h *Handler) GetDetail(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	detail, err := h.svc.GetDetail(r.Context(), id)
	if err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(detail))
}

// Review handles POST /tasks/{id}.
func (h *Handler) Review(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	var req Request
	if err := httputil.Bind(r, &req); err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	claims := middleware.GetClaims(r)
	if claims == nil {
		response.FromError(w, errcode.ErrUnauthorized)
		return
	}

	if err := h.svc.Review(r.Context(), id, claims.UserID, req); err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(nil))
}

// parseID extracts the {id} path parameter as int64.
func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
}
