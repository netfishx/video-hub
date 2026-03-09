// Package response provides a unified JSON response structure for the API.
package response

import (
	"errors"
	"net/http"

	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/ethanwang/video-hub/pkg/httputil"
)

// R is the standard API response envelope.
type R struct {
	Code int    `json:"code"`
	Msg  string `json:"msg,omitempty"`
	Data any    `json:"data,omitempty"`
}

// OK returns a success response with data.
func OK(data any) R { return R{Code: 0, Data: data} }

// Fail returns an error response with a message.
func Fail(msg string) R { return R{Code: 1, Msg: msg} }

// FromError writes an *errcode.Error as a JSON response.
func FromError(w http.ResponseWriter, e *errcode.Error) {
	httputil.JSON(w, e.HTTPStatus, R{Code: e.Code, Msg: e.Msg})
}

// FromServiceErr converts a service-layer error to an HTTP response.
// If err is an *errcode.Error it uses its code and status; otherwise it
// falls back to a generic internal server error.
func FromServiceErr(w http.ResponseWriter, err error) {
	var e *errcode.Error
	if errors.As(err, &e) {
		FromError(w, e)
		return
	}
	FromError(w, errcode.ErrInternal)
}

// Page wraps a paginated list response.
type Page struct {
	Items    any   `json:"items"`
	Total    int64 `json:"total"`
	PageNum  int   `json:"page_num"`
	PageSize int   `json:"page_size"`
}

// NewPage creates a Page from query results.
func NewPage(items any, total int64, pageNum, pageSize int) Page {
	return Page{Items: items, Total: total, PageNum: pageNum, PageSize: pageSize}
}
