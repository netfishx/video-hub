package user

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/errcode"
	"github.com/jackc/pgx/v5"
)

// Querier is the subset of db.Queries used by the user service.
type Querier interface {
	GetUserByID(ctx context.Context, id int64) (db.SysUser, error)
	GetUserByUsername(ctx context.Context, username string) (db.SysUser, error)
	ListUsers(ctx context.Context, arg db.ListUsersParams) ([]db.SysUser, error)
	CountUsers(ctx context.Context) (int64, error)
	CreateUser(ctx context.Context, arg db.CreateUserParams) (db.SysUser, error)
	UpdateUser(ctx context.Context, arg db.UpdateUserParams) error
	UpdateUserPassword(ctx context.Context, arg db.UpdateUserPasswordParams) error
	DeleteUser(ctx context.Context, id int64) error
	GetUserRoleIDs(ctx context.Context, userID int64) ([]int64, error)
	SetUserRoles(ctx context.Context, userID int64) error
	AddUserRole(ctx context.Context, arg db.AddUserRoleParams) error
}

// Service handles user management business logic.
type Service struct {
	q Querier
}

// NewService creates a new user Service.
func NewService(q Querier) *Service {
	return &Service{q: q}
}

// List returns a paginated list of users and the total count.
func (s *Service) List(ctx context.Context, offset, limit int) ([]Response, int64, error) {
	users, err := s.q.ListUsers(ctx, db.ListUsersParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}

	total, err := s.q.CountUsers(ctx)
	if err != nil {
		return nil, 0, err
	}

	result := make([]Response, 0, len(users))
	for _, u := range users {
		roleIDs, err := s.q.GetUserRoleIDs(ctx, u.ID)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, toResponse(u, roleIDs))
	}

	return result, total, nil
}

// GetByID returns a single user by ID.
func (s *Service) GetByID(ctx context.Context, id int64) (*Response, error) {
	u, err := s.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errcode.ErrUserNotFound
		}
		return nil, err
	}

	roleIDs, err := s.q.GetUserRoleIDs(ctx, u.ID)
	if err != nil {
		return nil, err
	}

	resp := toResponse(u, roleIDs)
	return &resp, nil
}

// Create creates a new user with the given roles.
func (s *Service) Create(ctx context.Context, req CreateUserRequest) (*Response, error) {
	// Check username uniqueness.
	_, err := s.q.GetUserByUsername(ctx, req.Username)
	if err == nil {
		return nil, errcode.ErrUserExists
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u, err := s.q.CreateUser(ctx, db.CreateUserParams{
		Username:     req.Username,
		PasswordHash: string(hash),
		Nickname:     req.Nickname,
		Email:        req.Email,
		Phone:        req.Phone,
		Status:       req.Status,
	})
	if err != nil {
		return nil, err
	}

	if err := s.assignRoles(ctx, u.ID, req.RoleIDs); err != nil {
		return nil, err
	}

	resp := toResponse(u, req.RoleIDs)
	return &resp, nil
}

// Update updates user info and reassigns roles.
func (s *Service) Update(ctx context.Context, id int64, req UpdateUserRequest) error {
	if err := s.q.UpdateUser(ctx, db.UpdateUserParams{
		ID:       id,
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		Status:   req.Status,
	}); err != nil {
		return err
	}

	return s.assignRoles(ctx, id, req.RoleIDs)
}

// Delete deletes a user. Returns an error if the user tries to delete themselves.
func (s *Service) Delete(ctx context.Context, id, currentUserID int64) error {
	if id == currentUserID {
		return errcode.ErrBadRequest
	}
	return s.q.DeleteUser(ctx, id)
}

// ResetPassword resets a user's password.
func (s *Service) ResetPassword(ctx context.Context, id int64, req ResetPasswordRequest) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.q.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           id,
		PasswordHash: string(hash),
	})
}

// assignRoles clears existing roles and assigns new ones.
func (s *Service) assignRoles(ctx context.Context, userID int64, roleIDs []int64) error {
	if err := s.q.SetUserRoles(ctx, userID); err != nil {
		return err
	}
	for _, rid := range roleIDs {
		if err := s.q.AddUserRole(ctx, db.AddUserRoleParams{
			UserID: userID,
			RoleID: rid,
		}); err != nil {
			return err
		}
	}
	return nil
}

// toResponse converts a db.SysUser to a Response.
func toResponse(u db.SysUser, roleIDs []int64) Response {
	return Response{
		ID:        u.ID,
		Username:  u.Username,
		Nickname:  u.Nickname,
		Email:     u.Email,
		Phone:     u.Phone,
		Status:    u.Status,
		RoleIDs:   roleIDs,
		CreatedAt: u.CreatedAt.Time,
		UpdatedAt: u.UpdatedAt.Time,
	}
}
