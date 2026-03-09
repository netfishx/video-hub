package httputil

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBind(t *testing.T) {
	body := `{"name":"alice","age":30}`
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

	var dst struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	if err := Bind(r, &dst); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if dst.Name != "alice" {
		t.Errorf("Name = %q, want %q", dst.Name, "alice")
	}
	if dst.Age != 30 {
		t.Errorf("Age = %d, want 30", dst.Age)
	}
}

func TestBindInvalidJSON(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{bad"))
	var dst struct{}
	if err := Bind(r, &dst); err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
}

func TestJSON(t *testing.T) {
	w := httptest.NewRecorder()
	JSON(w, http.StatusCreated, map[string]string{"id": "1"})

	if w.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", w.Code, http.StatusCreated)
	}
	ct := w.Header().Get("Content-Type")
	if !strings.Contains(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var result map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("json unmarshal: %v", err)
	}
	if result["id"] != "1" {
		t.Errorf("id = %q, want %q", result["id"], "1")
	}
}

func TestError(t *testing.T) {
	w := httptest.NewRecorder()
	Error(w, http.StatusBadRequest, "bad input")

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	var result map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("json unmarshal: %v", err)
	}
	if result["code"] != float64(1) {
		t.Errorf("code = %v, want 1", result["code"])
	}
	if result["msg"] != "bad input" {
		t.Errorf("msg = %v, want %q", result["msg"], "bad input")
	}
}

func TestRemoteIP(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "192.168.1.1:12345"
	if got := RemoteIP(r); got != "192.168.1.1" {
		t.Errorf("RemoteIP = %q, want %q", got, "192.168.1.1")
	}
}

func TestRemoteIPWithoutPort(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "192.168.1.1"
	if got := RemoteIP(r); got != "192.168.1.1" {
		t.Errorf("RemoteIP = %q, want %q", got, "192.168.1.1")
	}
}

func TestRealIPFromXRealIP(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Real-IP", "10.0.0.1")
	if got := RealIP(r); got != "10.0.0.1" {
		t.Errorf("RealIP = %q, want %q", got, "10.0.0.1")
	}
}

func TestRealIPFromXForwardedFor(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Forwarded-For", "10.0.0.1, 10.0.0.2")
	if got := RealIP(r); got != "10.0.0.1" {
		t.Errorf("RealIP = %q, want %q", got, "10.0.0.1")
	}
}

func TestRealIPFallback(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "172.16.0.1:8080"
	if got := RealIP(r); got != "172.16.0.1" {
		t.Errorf("RealIP = %q, want %q", got, "172.16.0.1")
	}
}

func TestParseOffsetPaginationDefaults(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	offset, limit := ParseOffsetPagination(r)
	if offset != 0 {
		t.Errorf("offset = %d, want 0", offset)
	}
	if limit != 20 {
		t.Errorf("limit = %d, want 20", limit)
	}
}

func TestParseOffsetPaginationCustom(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/?page=3&page_size=10", nil)
	offset, limit := ParseOffsetPagination(r)
	if offset != 20 {
		t.Errorf("offset = %d, want 20", offset)
	}
	if limit != 10 {
		t.Errorf("limit = %d, want 10", limit)
	}
}

func TestParseOffsetPaginationMaxPageSize(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/?page_size=500", nil)
	_, limit := ParseOffsetPagination(r)
	if limit != 20 {
		t.Errorf("limit = %d, want 20 (exceeded max)", limit)
	}
}

func TestParseOffsetPaginationInvalidValues(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/?page=-1&page_size=abc", nil)
	offset, limit := ParseOffsetPagination(r)
	if offset != 0 {
		t.Errorf("offset = %d, want 0", offset)
	}
	if limit != 20 {
		t.Errorf("limit = %d, want 20", limit)
	}
}
