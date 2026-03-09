package video

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/ethanwang/video-hub/pkg/httputil"
	"github.com/ethanwang/video-hub/pkg/response"
)

var errBadRequest = errcode.ErrBadRequest

// Handler handles HTTP requests for video management.
type Handler struct {
	svc *Service
}

// NewHandler creates a new video Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Routes returns a chi.Router with video endpoints mounted.
func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/upload-url", h.GenerateUploadURL)
	r.Post("/confirm", h.ConfirmUpload)
	r.Get("/", h.List)
	r.Get("/{id}", h.GetByID)
	r.Put("/{id}/status", h.UpdateStatus)
	return r
}

// GenerateUploadURL handles POST /upload-url.
func (h *Handler) GenerateUploadURL(w http.ResponseWriter, r *http.Request) {
	var req UploadURLRequest
	if err := httputil.Bind(r, &req); err != nil {
		response.FromError(w, errBadRequest)
		return
	}

	resp, err := h.svc.GenerateUploadURL(r.Context(), req)
	if err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(resp))
}

// ConfirmUpload handles POST /confirm.
func (h *Handler) ConfirmUpload(w http.ResponseWriter, r *http.Request) {
	var req ConfirmUploadRequest
	if err := httputil.Bind(r, &req); err != nil {
		response.FromError(w, errBadRequest)
		return
	}

	video, err := h.svc.ConfirmUpload(r.Context(), req)
	if err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusCreated, response.OK(video))
}

// List handles GET /.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	offset, limit := httputil.ParseOffsetPagination(r)

	var statusPtr *int16
	if s := r.URL.Query().Get("status"); s != "" {
		v, err := strconv.ParseInt(s, 10, 16)
		if err != nil {
			response.FromError(w, errBadRequest)
			return
		}
		status := int16(v)
		statusPtr = &status
	}

	items, total, err := h.svc.List(r.Context(), offset, limit, statusPtr)
	if err != nil {
		response.FromServiceErr(w, err)
		return
	}

	page := offset/limit + 1
	httputil.JSON(w, http.StatusOK, response.OK(response.NewPage(items, total, page, limit)))
}

// GetByID handles GET /{id}.
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		response.FromError(w, errBadRequest)
		return
	}

	video, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(video))
}

// UpdateStatus handles PUT /{id}/status.
func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		response.FromError(w, errBadRequest)
		return
	}

	var req UpdateStatusRequest
	if err := httputil.Bind(r, &req); err != nil {
		response.FromError(w, errBadRequest)
		return
	}

	if err := h.svc.UpdateStatus(r.Context(), id, req.Status); err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(nil))
}

// parseID extracts the {id} path parameter as int64.
func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
}
