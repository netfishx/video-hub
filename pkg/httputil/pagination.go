package httputil

import (
	"net/http"
	"strconv"
)

// ParseOffsetPagination extracts page-based pagination from query params
// "page" (default 1) and "page_size" (default 20, max 100).
// It returns the computed offset and limit for SQL queries.
func ParseOffsetPagination(r *http.Request) (offset, limit int) {
	page := 1
	limit = 20

	if s := r.URL.Query().Get("page"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			page = v
		}
	}
	if s := r.URL.Query().Get("page_size"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}

	offset = (page - 1) * limit
	return offset, limit
}
