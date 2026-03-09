package menu

import (
	"context"
	"sort"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/errcode"
)

// Querier is the subset of db.Queries used by the menu service.
type Querier interface {
	ListMenus(ctx context.Context) ([]db.SysMenu, error)
	GetMenuByID(ctx context.Context, id int64) (db.SysMenu, error)
	CreateMenu(ctx context.Context, arg db.CreateMenuParams) (db.SysMenu, error)
	UpdateMenu(ctx context.Context, arg db.UpdateMenuParams) error
	DeleteMenu(ctx context.Context, id int64) error
	CountChildMenus(ctx context.Context, parentID int64) (int64, error)
	CountRoleMenusByMenuID(ctx context.Context, menuID int64) (int64, error)
}

// Service handles menu business logic.
type Service struct {
	q Querier
}

// NewService creates a new menu Service.
func NewService(q Querier) *Service {
	return &Service{q: q}
}

// List returns all menus as a tree structure.
func (s *Service) List(ctx context.Context) ([]Tree, error) {
	menus, err := s.q.ListMenus(ctx)
	if err != nil {
		return nil, errcode.ErrInternal
	}
	return buildTree(menus), nil
}

// Create creates a new menu item.
func (s *Service) Create(ctx context.Context, req CreateMenuRequest) (*db.SysMenu, error) {
	m, err := s.q.CreateMenu(ctx, db.CreateMenuParams{
		ParentID: req.ParentID,
		Name:     req.Name,
		Type:     req.Type,
		Path:     req.Path,
		Icon:     req.Icon,
		Sort:     req.Sort,
		Perms:    req.Perms,
		Status:   req.Status,
	})
	if err != nil {
		return nil, errcode.ErrInternal
	}
	return &m, nil
}

// Update updates an existing menu item.
func (s *Service) Update(ctx context.Context, id int64, req UpdateMenuRequest) error {
	if _, err := s.q.GetMenuByID(ctx, id); err != nil {
		return errcode.ErrMenuNotFound
	}

	if err := s.q.UpdateMenu(ctx, db.UpdateMenuParams{
		ID:       id,
		ParentID: req.ParentID,
		Name:     req.Name,
		Type:     req.Type,
		Path:     req.Path,
		Icon:     req.Icon,
		Sort:     req.Sort,
		Perms:    req.Perms,
		Status:   req.Status,
	}); err != nil {
		return errcode.ErrInternal
	}
	return nil
}

// Delete removes a menu item after checking for children and role bindings.
func (s *Service) Delete(ctx context.Context, id int64) error {
	childCount, err := s.q.CountChildMenus(ctx, id)
	if err != nil {
		return errcode.ErrInternal
	}
	if childCount > 0 {
		return errcode.New(400, 1001, "该菜单存在子菜单，无法删除")
	}

	roleCount, err := s.q.CountRoleMenusByMenuID(ctx, id)
	if err != nil {
		return errcode.ErrInternal
	}
	if roleCount > 0 {
		return errcode.New(400, 1001, "该菜单已绑定角色，无法删除")
	}

	if err := s.q.DeleteMenu(ctx, id); err != nil {
		return errcode.ErrInternal
	}
	return nil
}

// buildTree converts a flat list of menus into a nested tree structure.
// Root nodes have ParentID == 0. Children are sorted by Sort field.
func buildTree(menus []db.SysMenu) []Tree {
	if len(menus) == 0 {
		return []Tree{}
	}

	// Build a map of parent_id -> children.
	childrenMap := make(map[int64][]Tree, len(menus))
	for _, m := range menus {
		node := Tree{
			ID:       m.ID,
			ParentID: m.ParentID,
			Name:     m.Name,
			Type:     m.Type,
			Path:     m.Path,
			Icon:     m.Icon,
			Sort:     m.Sort,
			Perms:    m.Perms,
			Status:   m.Status,
		}
		childrenMap[m.ParentID] = append(childrenMap[m.ParentID], node)
	}

	// Sort children by Sort field at each level.
	for pid := range childrenMap {
		sort.Slice(childrenMap[pid], func(i, j int) bool {
			return childrenMap[pid][i].Sort < childrenMap[pid][j].Sort
		})
	}

	// Recursively attach children.
	var attach func(nodes []Tree) []Tree
	attach = func(nodes []Tree) []Tree {
		for i := range nodes {
			if children, ok := childrenMap[nodes[i].ID]; ok {
				nodes[i].Children = attach(children)
			} else {
				nodes[i].Children = []Tree{}
			}
		}
		return nodes
	}

	roots := childrenMap[0]
	return attach(roots)
}
