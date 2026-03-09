package menu

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/ethanwang/video-hub/pkg/httputil"
	"github.com/ethanwang/video-hub/pkg/response"
)

// Handler handles HTTP requests for menu management.
type Handler struct {
	svc *Service
}

// NewHandler creates a new menu Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Routes returns a chi.Router with menu endpoints mounted.
func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Put("/{id}", h.Update)
	r.Delete("/{id}", h.Delete)
	return r
}

// List handles GET / and returns the menu tree.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	tree, err := h.svc.List(r.Context())
	if err != nil {
		response.FromServiceErr(w, err)
		return
	}
	httputil.JSON(w, http.StatusOK, response.OK(tree))
}

// Create handles POST / to create a new menu item.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateMenuRequest
	if err := httputil.Bind(r, &req); err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	m, err := h.svc.Create(r.Context(), req)
	if err != nil {
		response.FromServiceErr(w, err)
		return
	}

	httputil.JSON(w, http.StatusCreated, response.OK(m))
}

// Update handles PUT /{id} to update a menu item.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.FromError(w, errcode.ErrBadRequest)
		return
	}

	var req UpdateMenuRequest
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

// Delete handles DELETE /{id} to delete a menu item.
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
