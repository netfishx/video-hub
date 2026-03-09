// Package e2e provides end-to-end integration tests.
package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/ethanwang/video-hub/internal/config"
	"github.com/ethanwang/video-hub/internal/server"
	"github.com/ethanwang/video-hub/pkg/response"
)

var (
	testServer *httptest.Server
	testSrv    *server.Server
)

func TestMain(m *testing.M) {
	cfg, err := config.Load("../../configs/config.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	// Fix relative path for casbin model when running from internal/e2e/
	cfg.Casbin.ModelPath = "../../configs/casbin_model.conf"

	testSrv, err = server.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create server: %v\n", err)
		os.Exit(1)
	}

	// Add Casbin policies for super_admin (user:1)
	e := testSrv.Enforcer()
	policies := [][]string{
		{"role:super_admin", "video:list", "query"},
		{"role:super_admin", "video:detail", "query"},
		{"role:super_admin", "video:status", "update"},
		{"role:super_admin", "review:task", "query"},
		{"role:super_admin", "review:task", "approve"},
		{"role:super_admin", "creator:list", "query"},
		{"role:super_admin", "creator:status", "update"},
		{"role:super_admin", "dashboard:stat", "query"},
		{"role:super_admin", "user:list", "query"},
		{"role:super_admin", "user:list", "create"},
		{"role:super_admin", "user:list", "update"},
		{"role:super_admin", "user:list", "delete"},
		{"role:super_admin", "role:list", "query"},
		{"role:super_admin", "role:list", "create"},
		{"role:super_admin", "role:list", "update"},
		{"role:super_admin", "role:list", "delete"},
		{"role:super_admin", "menu:list", "query"},
		{"role:super_admin", "menu:list", "create"},
		{"role:super_admin", "menu:list", "update"},
		{"role:super_admin", "menu:list", "delete"},
		{"role:super_admin", "oplog:list", "query"},
		{"role:super_admin", "loginlog:list", "query"},
	}
	for _, p := range policies {
		if _, err := e.AddPolicy(p[0], p[1], p[2]); err != nil {
			fmt.Fprintf(os.Stderr, "add policy: %v\n", err)
		}
	}
	// user:1 belongs to role:super_admin
	if _, err := e.AddGroupingPolicy("user:1", "role:super_admin"); err != nil {
		fmt.Fprintf(os.Stderr, "add grouping policy: %v\n", err)
	}

	// Reset video statuses to pending (1) so review tests are idempotent
	if _, err := testSrv.Pool().Exec(context.Background(), "UPDATE video SET status = 1"); err != nil {
		fmt.Fprintf(os.Stderr, "reset video status: %v\n", err)
	}

	testServer = httptest.NewServer(testSrv.Handler())

	code := m.Run()

	testServer.Close()
	testSrv.Close()
	os.Exit(code)
}

func login(t *testing.T) string {
	t.Helper()
	body := `{"username":"admin","password":"admin123"}`
	resp, err := http.Post(testServer.URL+"/api/v1/auth/login", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("login request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("login failed: status=%d body=%s", resp.StatusCode, string(b))
	}

	var r response.R
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		t.Fatalf("decode login response: %v", err)
	}

	data, ok := r.Data.(map[string]any)
	if !ok {
		t.Fatalf("unexpected login data type: %T", r.Data)
	}
	token, ok := data["token"].(string)
	if !ok || token == "" {
		t.Fatal("no token in login response")
	}
	return token
}

func authGet(t *testing.T, token, path string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, testServer.URL+path, nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	return resp
}

func authPost(t *testing.T, token, path, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, testServer.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	return resp
}
