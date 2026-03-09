// Package middleware provides HTTP middleware for the video-hub server.
package middleware

import (
	"context"
	"net/http"

	"github.com/ethanwang/video-hub/internal/auth"
)

type contextKey string

const claimsKey contextKey = "claims"

// SetClaims stores JWT claims in the request context.
func SetClaims(r *http.Request, c *auth.Claims) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), claimsKey, c))
}

// GetClaims extracts JWT claims from the request context.
// Returns nil if not present.
func GetClaims(r *http.Request) *auth.Claims {
	v, _ := r.Context().Value(claimsKey).(*auth.Claims)
	return v
}
