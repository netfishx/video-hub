package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ethanwang/video-hub/internal/auth"
)

const casbinModelText = `
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act
`

func newTestEnforcer(t *testing.T) *casbin.Enforcer {
	t.Helper()
	m, err := model.NewModelFromString(casbinModelText)
	require.NoError(t, err)

	e, err := casbin.NewEnforcer(m)
	require.NoError(t, err)
	return e
}

func TestRequirePermission_Allowed(t *testing.T) {
	e := newTestEnforcer(t)
	_, err := e.AddPolicy("user:1", "video:list", "query")
	require.NoError(t, err)

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	mw := RequirePermission(e, "video:list", "query")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = SetClaims(req, &auth.Claims{UserID: 1, Username: "admin"})
	rec := httptest.NewRecorder()

	mw(next).ServeHTTP(rec, req)

	assert.True(t, called)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestRequirePermission_Denied(t *testing.T) {
	e := newTestEnforcer(t)
	// No policy for user:2

	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler should not be called")
	})

	mw := RequirePermission(e, "video:list", "query")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = SetClaims(req, &auth.Claims{UserID: 2, Username: "nobody"})
	rec := httptest.NewRecorder()

	mw(next).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusForbidden, rec.Code)
	assertErrorCode(t, rec, 1003)
}

func TestRequirePermission_NoClaims(t *testing.T) {
	e := newTestEnforcer(t)

	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler should not be called")
	})

	mw := RequirePermission(e, "video:list", "query")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// No claims set in context
	rec := httptest.NewRecorder()

	mw(next).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assertErrorCode(t, rec, 1002)
}

func TestRequirePermission_SuperAdmin(t *testing.T) {
	e := newTestEnforcer(t)

	// Grant super_admin role all permissions
	_, err := e.AddPolicy("role:super_admin", "video:list", "query")
	require.NoError(t, err)
	_, err = e.AddPolicy("role:super_admin", "review:task", "approve")
	require.NoError(t, err)

	// Assign user:10 to super_admin role
	_, err = e.AddGroupingPolicy("user:10", "role:super_admin")
	require.NoError(t, err)

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	mw := RequirePermission(e, "review:task", "approve")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = SetClaims(req, &auth.Claims{UserID: 10, Username: "superadmin"})
	rec := httptest.NewRecorder()

	mw(next).ServeHTTP(rec, req)

	assert.True(t, called)
	assert.Equal(t, http.StatusOK, rec.Code)
}
