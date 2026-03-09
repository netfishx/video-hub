package menu

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/errcode"
)

func TestBuildTree(t *testing.T) {
	menus := []db.SysMenu{
		{ID: 1, ParentID: 0, Name: "系统管理", Type: 1, Sort: 1},
		{ID: 2, ParentID: 0, Name: "视频管理", Type: 1, Sort: 2},
		{ID: 3, ParentID: 1, Name: "用户管理", Type: 2, Sort: 1},
		{ID: 4, ParentID: 1, Name: "角色管理", Type: 2, Sort: 2},
		{ID: 5, ParentID: 3, Name: "新增用户", Type: 3, Sort: 1, Perms: "user:create"},
	}

	tree := buildTree(menus)

	if len(tree) != 2 {
		t.Fatalf("expected 2 root nodes, got %d", len(tree))
	}

	// First root: 系统管理
	if tree[0].Name != "系统管理" {
		t.Errorf("expected first root '系统管理', got %q", tree[0].Name)
	}
	if len(tree[0].Children) != 2 {
		t.Fatalf("expected 2 children under 系统管理, got %d", len(tree[0].Children))
	}

	// 用户管理 should have 1 child (新增用户)
	userMgmt := tree[0].Children[0]
	if userMgmt.Name != "用户管理" {
		t.Errorf("expected '用户管理', got %q", userMgmt.Name)
	}
	if len(userMgmt.Children) != 1 {
		t.Fatalf("expected 1 child under 用户管理, got %d", len(userMgmt.Children))
	}
	if userMgmt.Children[0].Perms != "user:create" {
		t.Errorf("expected perms 'user:create', got %q", userMgmt.Children[0].Perms)
	}

	// 角色管理 should have 0 children (empty slice, not nil)
	roleMgmt := tree[0].Children[1]
	if roleMgmt.Name != "角色管理" {
		t.Errorf("expected '角色管理', got %q", roleMgmt.Name)
	}
	if roleMgmt.Children == nil {
		t.Error("expected empty slice for leaf Children, got nil")
	}

	// Second root: 视频管理 (no children)
	if tree[1].Name != "视频管理" {
		t.Errorf("expected second root '视频管理', got %q", tree[1].Name)
	}
	if len(tree[1].Children) != 0 {
		t.Errorf("expected 0 children under 视频管理, got %d", len(tree[1].Children))
	}
}

func TestBuildTree_Empty(t *testing.T) {
	tree := buildTree(nil)
	if tree == nil {
		t.Fatal("expected empty slice, got nil")
	}
	if len(tree) != 0 {
		t.Errorf("expected 0 nodes, got %d", len(tree))
	}
}

func TestBuildTree_Ordering(t *testing.T) {
	menus := []db.SysMenu{
		{ID: 1, ParentID: 0, Name: "C", Sort: 3},
		{ID: 2, ParentID: 0, Name: "A", Sort: 1},
		{ID: 3, ParentID: 0, Name: "B", Sort: 2},
	}

	tree := buildTree(menus)

	if len(tree) != 3 {
		t.Fatalf("expected 3 root nodes, got %d", len(tree))
	}
	expected := []string{"A", "B", "C"}
	for i, name := range expected {
		if tree[i].Name != name {
			t.Errorf("position %d: expected %q, got %q", i, name, tree[i].Name)
		}
	}
}

// fakeQuerier is a test double for MenuQuerier.
type fakeQuerier struct {
	childCount int64
	roleCount  int64
	deleted    bool
}

func (f *fakeQuerier) ListMenus(_ context.Context) ([]db.SysMenu, error) {
	return nil, nil
}

func (f *fakeQuerier) GetMenuByID(_ context.Context, _ int64) (db.SysMenu, error) {
	return db.SysMenu{ID: 1, Name: "test", CreatedAt: pgtype.Timestamptz{}, UpdatedAt: pgtype.Timestamptz{}}, nil
}

func (f *fakeQuerier) CreateMenu(_ context.Context, arg db.CreateMenuParams) (db.SysMenu, error) {
	return db.SysMenu{ID: 1, Name: arg.Name}, nil
}

func (f *fakeQuerier) UpdateMenu(_ context.Context, _ db.UpdateMenuParams) error {
	return nil
}

func (f *fakeQuerier) DeleteMenu(_ context.Context, _ int64) error {
	f.deleted = true
	return nil
}

func (f *fakeQuerier) CountChildMenus(_ context.Context, _ int64) (int64, error) {
	return f.childCount, nil
}

func (f *fakeQuerier) CountRoleMenusByMenuID(_ context.Context, _ int64) (int64, error) {
	return f.roleCount, nil
}

func TestDelete_HasChildren(t *testing.T) {
	q := &fakeQuerier{childCount: 2}
	svc := NewService(q)

	err := svc.Delete(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error when menu has children")
	}

	e, ok := err.(*errcode.Error)
	if !ok {
		t.Fatalf("expected *errcode.Error, got %T", err)
	}
	if e.HTTPStatus != 400 {
		t.Errorf("expected HTTP 400, got %d", e.HTTPStatus)
	}
	if q.deleted {
		t.Error("menu should not have been deleted")
	}
}

func TestDelete_BoundToRoles(t *testing.T) {
	q := &fakeQuerier{childCount: 0, roleCount: 3}
	svc := NewService(q)

	err := svc.Delete(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error when menu is bound to roles")
	}

	e, ok := err.(*errcode.Error)
	if !ok {
		t.Fatalf("expected *errcode.Error, got %T", err)
	}
	if e.HTTPStatus != 400 {
		t.Errorf("expected HTTP 400, got %d", e.HTTPStatus)
	}
	if q.deleted {
		t.Error("menu should not have been deleted")
	}
}

func TestDelete_Success(t *testing.T) {
	q := &fakeQuerier{childCount: 0, roleCount: 0}
	svc := NewService(q)

	err := svc.Delete(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !q.deleted {
		t.Error("expected menu to be deleted")
	}
}
