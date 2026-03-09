package middleware

import (
	"fmt"
	"net/http"

	"github.com/casbin/casbin/v2"

	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/ethanwang/video-hub/pkg/response"
)

// RequirePermission returns middleware that checks Casbin enforcement.
// obj is the permission object (e.g., "video:list"), act is the action (e.g., "query").
// Subject format: "user:<userID>" (e.g., "user:1").
func RequirePermission(e *casbin.Enforcer, obj, act string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetClaims(r)
			if claims == nil {
				response.FromError(w, errcode.ErrUnauthorized)
				return
			}

			sub := fmt.Sprintf("user:%d", claims.UserID)
			ok, err := e.Enforce(sub, obj, act)
			if err != nil || !ok {
				response.FromError(w, errcode.ErrForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
