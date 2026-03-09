package role

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/casbin/casbin/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/errcode"
)

// Querier is the subset of db.Queries used by the role service.
type Querier interface {
	GetRoleByID(ctx context.Context, id int64) (db.SysRole, error)
	GetRoleByCode(ctx context.Context, code string) (db.SysRole, error)
	ListRoles(ctx context.Context) ([]db.SysRole, error)
	CountRoles(ctx context.Context) (int64, error)
	CreateRole(ctx context.Context, arg db.CreateRoleParams) (db.SysRole, error)
	UpdateRole(ctx context.Context, arg db.UpdateRoleParams) error
	DeleteRole(ctx context.Context, id int64) error
	GetRoleMenuIDs(ctx context.Context, roleID int64) ([]int64, error)
	DeleteRoleMenus(ctx context.Context, roleID int64) error
	AddRoleMenu(ctx context.Context, arg db.AddRoleMenuParams) error
	CountUsersByRoleID(ctx context.Context, roleID int64) (int64, error)
	GetRolePermissions(ctx context.Context, roleID int64) ([]string, error)
}

// Service handles role management business logic.
type Service struct {
	q      Querier
	withTx func(ctx context.Context, fn func(Querier) error) error
	e      *casbin.Enforcer
}

// NewService creates a new role Service.
func NewService(q Querier, pool *pgxpool.Pool, e *casbin.Enforcer) *Service {
	return &Service{
		q: q,
		withTx: func(ctx context.Context, fn func(Querier) error) error {
			return db.ExecTx(ctx, pool, func(q *db.Queries) error {
				return fn(q)
			})
		},
		e: e,
	}
}

// List returns all roles with their menu IDs.
func (s *Service) List(ctx context.Context) ([]Response, int64, error) {
	roles, err := s.q.ListRoles(ctx)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.q.CountRoles(ctx)
	if err != nil {
		return nil, 0, err
	}

	result := make([]Response, 0, len(roles))
	for _, r := range roles {
		menuIDs, err := s.q.GetRoleMenuIDs(ctx, r.ID)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, toResponse(r, menuIDs))
	}

	return result, total, nil
}

// GetByID returns a single role by ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*Response, error) {
	r, err := s.q.GetRoleByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errcode.ErrRoleNotFound
		}
		return nil, err
	}

	menuIDs, err := s.q.GetRoleMenuIDs(ctx, r.ID)
	if err != nil {
		return nil, err
	}

	resp := toResponse(r, menuIDs)
	return &resp, nil
}

// Create creates a new role, binds menus, and syncs Casbin policies.
func (s *Service) Create(ctx context.Context, req CreateRoleRequest) (*Response, error) {
	// Check code uniqueness.
	_, err := s.q.GetRoleByCode(ctx, req.Code)
	if err == nil {
		return nil, errcode.ErrRoleInUse
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	var r db.SysRole
	if err := s.withTx(ctx, func(q Querier) error {
		var txErr error
		r, txErr = q.CreateRole(ctx, db.CreateRoleParams{
			Name:   req.Name,
			Code:   req.Code,
			Sort:   req.Sort,
			Status: req.Status,
		})
		if txErr != nil {
			return txErr
		}
		return bindMenus(ctx, q, r.ID, req.MenuIDs)
	}); err != nil {
		return nil, err
	}

	if err := s.syncRolePolicies(ctx, r.ID, r.Code); err != nil {
		return nil, err
	}

	resp := toResponse(r, req.MenuIDs)
	return &resp, nil
}

// Update updates a role, rebinds menus, and resyncs Casbin policies.
func (s *Service) Update(ctx context.Context, id int64, req UpdateRoleRequest) error {
	r, err := s.q.GetRoleByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errcode.ErrRoleNotFound
		}
		return err
	}

	if err := s.withTx(ctx, func(q Querier) error {
		if err := q.UpdateRole(ctx, db.UpdateRoleParams{
			ID:     id,
			Name:   req.Name,
			Code:   req.Code,
			Sort:   req.Sort,
			Status: req.Status,
		}); err != nil {
			return err
		}
		if err := q.DeleteRoleMenus(ctx, id); err != nil {
			return err
		}
		return bindMenus(ctx, q, id, req.MenuIDs)
	}); err != nil {
		return err
	}

	// If code changed, clean up old policies first.
	if r.Code != req.Code {
		_, _ = s.e.RemoveFilteredPolicy(0, "role:"+r.Code)
	}

	return s.syncRolePolicies(ctx, id, req.Code)
}

// Delete deletes a role, its menu bindings, and its Casbin policies.
func (s *Service) Delete(ctx context.Context, id int64) error {
	count, err := s.q.CountUsersByRoleID(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return errcode.ErrRoleInUse
	}

	r, err := s.q.GetRoleByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errcode.ErrRoleNotFound
		}
		return err
	}

	if err := s.withTx(ctx, func(q Querier) error {
		if err := q.DeleteRoleMenus(ctx, id); err != nil {
			return err
		}
		return q.DeleteRole(ctx, id)
	}); err != nil {
		return err
	}

	_, _ = s.e.RemoveFilteredPolicy(0, "role:"+r.Code)
	s.savePolicy()

	return nil
}

// syncRolePolicies removes old Casbin policies for the role and adds new ones
// based on the role's menu permissions.
func (s *Service) syncRolePolicies(ctx context.Context, roleID int64, roleCode string) error {
	sub := "role:" + roleCode

	_, _ = s.e.RemoveFilteredPolicy(0, sub)

	perms, err := s.q.GetRolePermissions(ctx, roleID)
	if err != nil {
		return err
	}

	for _, perm := range perms {
		parts := strings.SplitN(perm, ":", 3)
		if len(parts) != 3 {
			continue
		}
		obj := parts[0] + ":" + parts[1]
		act := parts[2]
		if _, err := s.e.AddPolicy(sub, obj, act); err != nil {
			return err
		}
	}

	s.savePolicy()
	return nil
}

// savePolicy persists Casbin policies if an adapter is configured.
// It logs a warning on failure.
func (s *Service) savePolicy() {
	if s.e.GetAdapter() == nil {
		return
	}
	if err := s.e.SavePolicy(); err != nil {
		slog.Warn("failed to save casbin policy", "error", err)
	}
}

// bindMenus adds menu bindings for a role using the given Querier (supports tx).
func bindMenus(ctx context.Context, q Querier, roleID int64, menuIDs []int64) error {
	for _, mid := range menuIDs {
		if err := q.AddRoleMenu(ctx, db.AddRoleMenuParams{
			RoleID: roleID,
			MenuID: mid,
		}); err != nil {
			return err
		}
	}
	return nil
}

// toResponse converts a db.SysRole to a Response.
func toResponse(r db.SysRole, menuIDs []int64) Response {
	return Response{
		ID:        r.ID,
		Name:      r.Name,
		Code:      r.Code,
		Sort:      r.Sort,
		Status:    r.Status,
		MenuIDs:   menuIDs,
		CreatedAt: r.CreatedAt.Time,
		UpdatedAt: r.UpdatedAt.Time,
	}
}
