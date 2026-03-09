package user

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/ethanwang/video-hub/pkg/httputil"
	"github.com/ethanwang/video-hub/pkg/middleware"
	"github.com/ethanwang/video-hub/pkg/response"
)

// Handler handles HTTP requests for user management.
type Handler struct {
	svc *Service
}

// NewHandler creates a new user Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Routes returns a chi.Router with user endpoints mounted.
func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Get("/{id}", h.GetByID)
	r.Put("/{id}", h.Update)
	r.Delete("/{id}", h.Delete)
	r.Put("/{id}/password", h.ResetPassword)
	return r
}

// List returns a paginated list of users.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	offset, limit := httputil.ParseOffsetPagination(r)

	users, total, err := h.svc.List(r.Context(), offset, limit)
	if err != nil {
		slog.Error("failed to list users", "error", err)
		response.FromError(w, errcode.ErrInternal)
		return
	}

	page := offset/limit + 1
	httputil.JSON(w, http.StatusOK, response.OK(response.NewPage(users, total, page, limit)))
}

// Create handles creating a new user.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := httputil.Bind(r, &req); err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	u, err := h.svc.Create(r.Context(), req)
	if err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(u))
}

// GetByID returns a single user by ID.
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	u, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(u))
}

// Update handles updating a user.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	var req UpdateUserRequest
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

// Delete handles deleting a user.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	claims := middleware.GetClaims(r)
	if claims == nil {
		response.FromError(w, errcode.ErrUnauthorized)
		return
	}

	if err := h.svc.Delete(r.Context(), id, claims.UserID); err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(nil))
}

// ResetPassword handles resetting a user's password.
func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	var req ResetPasswordRequest
	if err := httputil.Bind(r, &req); err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	if err := h.svc.ResetPassword(r.Context(), id, req); err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusOK, response.OK(nil))
}
