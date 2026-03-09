package role

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/response"
)

func newHandlerTestEnforcer(t *testing.T) *casbin.Enforcer {
	t.Helper()
	m, err := model.NewModelFromString(casbinModelText)
	require.NoError(t, err)
	e, err := casbin.NewEnforcer(m)
	require.NoError(t, err)
	return e
}

func newTestRouter(q *fakeQuerier, e *casbin.Enforcer) chi.Router {
	svc := newTestRoleService(q, e)
	h := NewHandler(svc)

	r := chi.NewRouter()
	r.Mount("/roles", h.Routes())
	return r
}

func TestHandler_List(t *testing.T) {
	q := newFakeQuerier()
	q.roles[1] = db.SysRole{ID: 1, Code: "admin", Name: "Admin"}
	q.roles[2] = db.SysRole{ID: 2, Code: "reviewer", Name: "Reviewer"}

	e := newHandlerTestEnforcer(t)
	r := newTestRouter(q, e)

	req := httptest.NewRequest(http.MethodGet, "/roles", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}

func TestHandler_Create_Success(t *testing.T) {
	q := newFakeQuerier()
	e := newHandlerTestEnforcer(t)
	r := newTestRouter(q, e)

	body, _ := json.Marshal(CreateRoleRequest{
		Name:    "Operator",
		Code:    "operator",
		Sort:    2,
		Status:  1,
		MenuIDs: []int64{10, 20},
	})
	req := httptest.NewRequest(http.MethodPost, "/roles", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}

func TestHandler_Delete_InUse(t *testing.T) {
	q := newFakeQuerier()
	q.roles[1] = db.SysRole{ID: 1, Code: "reviewer"}
	q.users[1] = 5

	e := newHandlerTestEnforcer(t)
	r := newTestRouter(q, e)

	req := httptest.NewRequest(http.MethodDelete, "/roles/1", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 3004, resp.Code)
}

func TestHandler_GetByID(t *testing.T) {
	q := newFakeQuerier()
	q.roles[1] = db.SysRole{ID: 1, Code: "admin", Name: "Admin"}
	q.menus[1] = []int64{10}

	e := newHandlerTestEnforcer(t)
	r := newTestRouter(q, e)

	req := httptest.NewRequest(http.MethodGet, "/roles/1", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}

func TestHandler_Delete_Success(t *testing.T) {
	q := newFakeQuerier()
	q.roles[1] = db.SysRole{ID: 1, Code: "reviewer"}
	q.byCode["reviewer"] = q.roles[1]

	e := newHandlerTestEnforcer(t)
	r := newTestRouter(q, e)

	req := httptest.NewRequest(http.MethodDelete, "/roles/1", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.R
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Code)
}
