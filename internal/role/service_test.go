package role

import (
	"context"
	"testing"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/errcode"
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

// fakeQuerier implements Querier for testing.
type fakeQuerier struct {
	roles    map[int64]db.SysRole
	byCode   map[string]db.SysRole
	menus    map[int64][]int64 // roleID -> menuIDs
	perms    map[int64][]string
	users    map[int64]int64 // roleID -> user count
	createID int64
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{
		roles:    make(map[int64]db.SysRole),
		byCode:   make(map[string]db.SysRole),
		menus:    make(map[int64][]int64),
		perms:    make(map[int64][]string),
		users:    make(map[int64]int64),
		createID: 100,
	}
}

func (f *fakeQuerier) GetRoleByID(_ context.Context, id int64) (db.SysRole, error) {
	r, ok := f.roles[id]
	if !ok {
		return db.SysRole{}, pgx.ErrNoRows
	}
	return r, nil
}

func (f *fakeQuerier) GetRoleByCode(_ context.Context, code string) (db.SysRole, error) {
	r, ok := f.byCode[code]
	if !ok {
		return db.SysRole{}, pgx.ErrNoRows
	}
	return r, nil
}

func (f *fakeQuerier) ListRoles(_ context.Context) ([]db.SysRole, error) {
	result := make([]db.SysRole, 0, len(f.roles))
	for _, r := range f.roles {
		result = append(result, r)
	}
	return result, nil
}

func (f *fakeQuerier) CountRoles(_ context.Context) (int64, error) {
	return int64(len(f.roles)), nil
}

func (f *fakeQuerier) CreateRole(_ context.Context, arg db.CreateRoleParams) (db.SysRole, error) {
	f.createID++
	r := db.SysRole{
		ID:     f.createID,
		Name:   arg.Name,
		Code:   arg.Code,
		Sort:   arg.Sort,
		Status: arg.Status,
	}
	f.roles[r.ID] = r
	f.byCode[r.Code] = r
	return r, nil
}

func (f *fakeQuerier) UpdateRole(_ context.Context, arg db.UpdateRoleParams) error {
	r, ok := f.roles[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	delete(f.byCode, r.Code)
	r.Name = arg.Name
	r.Code = arg.Code
	r.Sort = arg.Sort
	r.Status = arg.Status
	f.roles[arg.ID] = r
	f.byCode[r.Code] = r
	return nil
}

func (f *fakeQuerier) DeleteRole(_ context.Context, id int64) error {
	r, ok := f.roles[id]
	if ok {
		delete(f.byCode, r.Code)
	}
	delete(f.roles, id)
	return nil
}

func (f *fakeQuerier) GetRoleMenuIDs(_ context.Context, roleID int64) ([]int64, error) {
	return f.menus[roleID], nil
}

func (f *fakeQuerier) DeleteRoleMenus(_ context.Context, roleID int64) error {
	delete(f.menus, roleID)
	return nil
}

func (f *fakeQuerier) AddRoleMenu(_ context.Context, arg db.AddRoleMenuParams) error {
	f.menus[arg.RoleID] = append(f.menus[arg.RoleID], arg.MenuID)
	return nil
}

func (f *fakeQuerier) CountUsersByRoleID(_ context.Context, roleID int64) (int64, error) {
	return f.users[roleID], nil
}

func (f *fakeQuerier) GetRolePermissions(_ context.Context, roleID int64) ([]string, error) {
	return f.perms[roleID], nil
}

func newTestRoleService(q *fakeQuerier, e *casbin.Enforcer) *Service {
	return &Service{
		q: q,
		withTx: func(_ context.Context, fn func(Querier) error) error {
			return fn(q)
		},
		e: e,
	}
}

func newTestEnforcer(t *testing.T) *casbin.Enforcer {
	t.Helper()
	m, err := model.NewModelFromString(casbinModelText)
	require.NoError(t, err)
	e, err := casbin.NewEnforcer(m)
	require.NoError(t, err)
	return e
}

func TestCreate_Success(t *testing.T) {
	q := newFakeQuerier()
	// Simulate button menus with perms that will be returned after binding.
	q.perms[101] = []string{"video:list:query", "video:detail:query"}

	e := newTestEnforcer(t)
	svc := newTestRoleService(q, e)

	resp, err := svc.Create(context.Background(), CreateRoleRequest{
		Name:    "Reviewer",
		Code:    "reviewer",
		Sort:    1,
		Status:  1,
		MenuIDs: []int64{10, 20, 30},
	})

	require.NoError(t, err)
	assert.Equal(t, "reviewer", resp.Code)
	assert.Equal(t, "Reviewer", resp.Name)
	assert.Equal(t, []int64{10, 20, 30}, resp.MenuIDs)

	// Verify Casbin policies were added.
	ok, _ := e.Enforce("role:reviewer", "video:list", "query")
	assert.True(t, ok)
	ok, _ = e.Enforce("role:reviewer", "video:detail", "query")
	assert.True(t, ok)
}

func TestCreate_DuplicateCode(t *testing.T) {
	q := newFakeQuerier()
	q.byCode["reviewer"] = db.SysRole{ID: 1, Code: "reviewer"}

	e := newTestEnforcer(t)
	svc := newTestRoleService(q, e)

	_, err := svc.Create(context.Background(), CreateRoleRequest{
		Name: "Reviewer",
		Code: "reviewer",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, errcode.ErrRoleInUse)
}

func TestUpdate_SyncsCasbin(t *testing.T) {
	q := newFakeQuerier()
	q.roles[1] = db.SysRole{ID: 1, Code: "reviewer"}
	q.byCode["reviewer"] = q.roles[1]
	q.menus[1] = []int64{10}

	e := newTestEnforcer(t)
	// Add old policy.
	_, _ = e.AddPolicy("role:reviewer", "video:list", "query")

	// After update, perms will be different.
	q.perms[1] = []string{"review:task:approve"}

	svc := newTestRoleService(q, e)
	err := svc.Update(context.Background(), 1, UpdateRoleRequest{
		Name:    "Reviewer",
		Code:    "reviewer",
		Sort:    1,
		Status:  1,
		MenuIDs: []int64{20, 30},
	})

	require.NoError(t, err)

	// Old policy should be removed.
	ok, _ := e.Enforce("role:reviewer", "video:list", "query")
	assert.False(t, ok)

	// New policy should be present.
	ok, _ = e.Enforce("role:reviewer", "review:task", "approve")
	assert.True(t, ok)

	// Menus should be rebound.
	assert.Equal(t, []int64{20, 30}, q.menus[1])
}

func TestDelete_HasUsers(t *testing.T) {
	q := newFakeQuerier()
	q.roles[1] = db.SysRole{ID: 1, Code: "reviewer"}
	q.users[1] = 3

	e := newTestEnforcer(t)
	svc := newTestRoleService(q, e)

	err := svc.Delete(context.Background(), 1)

	require.Error(t, err)
	assert.ErrorIs(t, err, errcode.ErrRoleInUse)
}

func TestDelete_Success(t *testing.T) {
	q := newFakeQuerier()
	q.roles[1] = db.SysRole{ID: 1, Code: "reviewer"}
	q.byCode["reviewer"] = q.roles[1]
	q.menus[1] = []int64{10, 20}

	e := newTestEnforcer(t)
	_, _ = e.AddPolicy("role:reviewer", "video:list", "query")

	svc := newTestRoleService(q, e)
	err := svc.Delete(context.Background(), 1)

	require.NoError(t, err)

	// Role should be deleted.
	_, exists := q.roles[1]
	assert.False(t, exists)

	// Menus should be cleaned.
	assert.Nil(t, q.menus[1])

	// Casbin policies should be removed.
	ok, _ := e.Enforce("role:reviewer", "video:list", "query")
	assert.False(t, ok)
}

func TestGetByID_NotFound(t *testing.T) {
	q := newFakeQuerier()
	e := newTestEnforcer(t)
	svc := newTestRoleService(q, e)

	_, err := svc.GetByID(context.Background(), 999)

	require.Error(t, err)
	assert.ErrorIs(t, err, errcode.ErrRoleNotFound)
}

func TestGetByID_Success(t *testing.T) {
	q := newFakeQuerier()
	q.roles[1] = db.SysRole{ID: 1, Code: "reviewer", Name: "Reviewer"}
	q.menus[1] = []int64{10, 20}

	e := newTestEnforcer(t)
	svc := newTestRoleService(q, e)

	resp, err := svc.GetByID(context.Background(), 1)

	require.NoError(t, err)
	assert.Equal(t, int64(1), resp.ID)
	assert.Equal(t, "reviewer", resp.Code)
	assert.Equal(t, []int64{10, 20}, resp.MenuIDs)
}

func TestList_Success(t *testing.T) {
	q := newFakeQuerier()
	q.roles[1] = db.SysRole{ID: 1, Code: "admin", Name: "Admin"}
	q.roles[2] = db.SysRole{ID: 2, Code: "reviewer", Name: "Reviewer"}
	q.menus[1] = []int64{10}
	q.menus[2] = []int64{20, 30}

	e := newTestEnforcer(t)
	svc := newTestRoleService(q, e)

	roles, total, err := svc.List(context.Background())

	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, roles, 2)
}
