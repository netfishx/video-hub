package role

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/ethanwang/video-hub/pkg/httputil"
	"github.com/ethanwang/video-hub/pkg/response"
)

// Handler handles HTTP requests for role management.
type Handler struct {
	svc *Service
}

// NewHandler creates a new role Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Routes returns a chi.Router with role endpoints mounted.
func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Get("/{id}", h.GetByID)
	r.Put("/{id}", h.Update)
	r.Delete("/{id}", h.Delete)
	return r
}

// List returns all roles.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	roles, total, err := h.svc.List(r.Context())
	if err != nil {
		slog.Error("failed to list roles", "error", err)
		response.FromError(w, errcode.ErrInternal)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(response.NewPage(roles, total, 1, int(total))))
}

// Create handles creating a new role.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRoleRequest
	if err := httputil.Bind(r, &req); err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	role, err := h.svc.Create(r.Context(), req)
	if err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(role))
}

// GetByID returns a single role by ID.
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	role, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(role))
}

// Update handles updating a role.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	var req UpdateRoleRequest
	if err := httputil.Bind(r, &req); err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	if err := h.svc.Update(r.Context(), id, req); err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(nil))
}

// Delete handles deleting a role.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(nil))
}
