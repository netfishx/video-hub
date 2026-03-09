package errcode

import (
	"net/http"
	"testing"
)

func TestErrorImplementsErrorInterface(t *testing.T) {
	// Verify *Error satisfies the error interface at compile time.
	var _ error = (*Error)(nil)

	want := "1001: 请求参数错误"
	if got := ErrBadRequest.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestNewSetsFields(t *testing.T) {
	e := New(http.StatusTeapot, 9999, "test msg")
	if e.HTTPStatus != http.StatusTeapot {
		t.Errorf("HTTPStatus = %d, want %d", e.HTTPStatus, http.StatusTeapot)
	}
	if e.Code != 9999 {
		t.Errorf("Code = %d, want 9999", e.Code)
	}
	if e.Msg != "test msg" {
		t.Errorf("Msg = %q, want %q", e.Msg, "test msg")
	}
}

func TestHTTPStatusMapping(t *testing.T) {
	tests := []struct {
		name   string
		err    *Error
		status int
	}{
		{"ErrBadRequest", ErrBadRequest, http.StatusBadRequest},
		{"ErrUnauthorized", ErrUnauthorized, http.StatusUnauthorized},
		{"ErrForbidden", ErrForbidden, http.StatusForbidden},
		{"ErrNotFound", ErrNotFound, http.StatusNotFound},
		{"ErrInternal", ErrInternal, http.StatusInternalServerError},
		{"ErrWrongPassword", ErrWrongPassword, http.StatusUnauthorized},
		{"ErrUserExists", ErrUserExists, http.StatusConflict},
		{"ErrVideoNotFound", ErrVideoNotFound, http.StatusNotFound},
		{"ErrAlreadyReviewed", ErrAlreadyReviewed, http.StatusConflict},
		{"ErrCreatorBanned", ErrCreatorBanned, http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.HTTPStatus != tt.status {
				t.Errorf("%s.HTTPStatus = %d, want %d", tt.name, tt.err.HTTPStatus, tt.status)
			}
		})
	}
}
