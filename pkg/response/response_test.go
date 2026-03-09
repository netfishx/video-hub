package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ethanwang/video-hub/pkg/errcode"
)

func TestOK(t *testing.T) {
	r := OK(map[string]string{"id": "1"})
	if r.Code != 0 {
		t.Errorf("Code = %d, want 0", r.Code)
	}
	if r.Msg != "" {
		t.Errorf("Msg = %q, want empty", r.Msg)
	}
	if r.Data == nil {
		t.Error("Data is nil, want non-nil")
	}
}

func TestFail(t *testing.T) {
	r := Fail("something went wrong")
	if r.Code != 1 {
		t.Errorf("Code = %d, want 1", r.Code)
	}
	if r.Msg != "something went wrong" {
		t.Errorf("Msg = %q, want %q", r.Msg, "something went wrong")
	}
}

func TestFromError(t *testing.T) {
	w := httptest.NewRecorder()
	FromError(w, errcode.ErrNotFound)

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", w.Code, http.StatusNotFound)
	}

	var r R
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("json unmarshal: %v", err)
	}
	if r.Code != 1004 {
		t.Errorf("Code = %d, want 1004", r.Code)
	}
	if r.Msg != "资源不存在" {
		t.Errorf("Msg = %q, want %q", r.Msg, "资源不存在")
	}
}

func TestFromServiceErrWithErrcodeError(t *testing.T) {
	w := httptest.NewRecorder()
	FromServiceErr(w, errcode.ErrUserExists)

	if w.Code != http.StatusConflict {
		t.Errorf("status = %d, want %d", w.Code, http.StatusConflict)
	}

	var r R
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("json unmarshal: %v", err)
	}
	if r.Code != 3002 {
		t.Errorf("Code = %d, want 3002", r.Code)
	}
}

func TestFromServiceErrWithGenericError(t *testing.T) {
	w := httptest.NewRecorder()
	FromServiceErr(w, errors.New("unexpected"))

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", w.Code, http.StatusInternalServerError)
	}

	var r R
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		t.Fatalf("json unmarshal: %v", err)
	}
	if r.Code != 1005 {
		t.Errorf("Code = %d, want 1005", r.Code)
	}
}

func TestNewPage(t *testing.T) {
	items := []string{"a", "b"}
	p := NewPage(items, 100, 1, 20)
	if p.Total != 100 {
		t.Errorf("Total = %d, want 100", p.Total)
	}
	if p.PageNum != 1 {
		t.Errorf("PageNum = %d, want 1", p.PageNum)
	}
	if p.PageSize != 20 {
		t.Errorf("PageSize = %d, want 20", p.PageSize)
	}
}
