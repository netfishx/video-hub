// Package httputil provides HTTP helper functions for request parsing and
// response writing.
package httputil

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
)

// Bind decodes the JSON request body into v.
func Bind(r *http.Request, v any) error {
	defer func() { _ = r.Body.Close() }()
	return json.NewDecoder(r.Body).Decode(v)
}

// JSON writes v as a JSON response with the given HTTP status code.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Error writes a generic JSON error response.
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]any{"code": 1, "msg": msg})
}

// RemoteIP extracts the IP from r.RemoteAddr (the TCP peer address).
// This is safe for untrusted environments since clients cannot spoof it.
func RemoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// RealIP extracts the client IP from X-Real-IP or X-Forwarded-For headers,
// falling back to r.RemoteAddr.
//
// WARNING: This trusts client-supplied headers. Only use when the application
// sits behind a trusted reverse proxy.
func RealIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if i := strings.Index(xff, ","); i > 0 {
			return strings.TrimSpace(xff[:i])
		}
		return xff
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
