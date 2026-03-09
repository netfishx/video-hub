package auth

import (
	"net/http"

	"github.com/ethanwang/video-hub/internal/loginlog"
	"github.com/ethanwang/video-hub/pkg/httputil"
	"github.com/ethanwang/video-hub/pkg/response"
)

// Handler handles HTTP requests for authentication.
type Handler struct {
	svc      *Service
	loginLog *loginlog.Service
}

// NewHandler creates a new auth Handler.
func NewHandler(svc *Service, loginLog *loginlog.Service) *Handler {
	return &Handler{svc: svc, loginLog: loginLog}
}

// Login handles POST /api/v1/auth/login.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := httputil.Bind(r, &req); err != nil {
		response.FromError(w, errcodeBadRequest)
		return
	}

	resp, err := h.svc.Authenticate(r.Context(), req)
	if err != nil {
		if h.loginLog != nil {
			h.recordLogin(r, req.Username, 0, err.Error())
		}
		response.FromServiceErr(w, err)
		return
	}

	if h.loginLog != nil {
		h.recordLogin(r, req.Username, 1, "success")
	}

	httputil.JSON(w, http.StatusOK, response.OK(resp))
}

// Logout handles POST /api/v1/auth/logout.
func (h *Handler) Logout(w http.ResponseWriter, _ *http.Request) {
	httputil.JSON(w, http.StatusOK, response.OK(nil))
}
