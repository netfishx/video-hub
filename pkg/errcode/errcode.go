// Package errcode defines structured error codes for the video-hub API.
package errcode

import "fmt"

// Error represents a structured API error with HTTP status and business code.
type Error struct {
	HTTPStatus int
	Code       int
	Msg        string
}

func (e *Error) Error() string { return fmt.Sprintf("%d: %s", e.Code, e.Msg) }

// New creates a new Error sentinel value.
func New(httpStatus, code int, msg string) *Error {
	return &Error{HTTPStatus: httpStatus, Code: code, Msg: msg}
}
