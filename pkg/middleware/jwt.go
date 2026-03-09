package middleware

import (
	"net/http"
	"strings"

	"github.com/ethanwang/video-hub/internal/auth"
	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/ethanwang/video-hub/pkg/response"
)

// JWTAuth returns middleware that validates JWT tokens from the Authorization header.
// On success it stores the parsed *auth.Claims in the request context.
func JWTAuth(jwtSvc *auth.JWTService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				response.FromError(w, errcode.ErrUnauthorized)
				return
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" || strings.TrimSpace(parts[1]) == "" {
				response.FromError(w, errcode.ErrUnauthorized)
				return
			}

			token := strings.TrimSpace(parts[1])
			claims, err := jwtSvc.Parse(token)
			if err != nil {
				response.FromServiceErr(w, err)
				return
			}

			r = SetClaims(r, claims)
			next.ServeHTTP(w, r)
		})
	}
}
