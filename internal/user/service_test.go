package user

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/pkg/errcode"
)

// fakeQuerier implements Querier for testing.
type fakeQuerier struct {
	users    map[int64]db.SysUser
	byName   map[string]db.SysUser
	roles    map[int64][]int64
	created  db.SysUser
	createID int64
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{
		users:    make(map[int64]db.SysUser),
		byName:   make(map[string]db.SysUser),
		roles:    make(map[int64][]int64),
		createID: 100,
	}
}

func (f *fakeQuerier) GetUserByID(_ context.Context, id int64) (db.SysUser, error) {
	u, ok := f.users[id]
	if !ok {
		return db.SysUser{}, pgx.ErrNoRows
	}
	return u, nil
}

func (f *fakeQuerier) GetUserByUsername(_ context.Context, username string) (db.SysUser, error) {
	u, ok := f.byName[username]
	if !ok {
		return db.SysUser{}, pgx.ErrNoRows
	}
	return u, nil
}

func (f *fakeQuerier) ListUsers(_ context.Context, _ db.ListUsersParams) ([]db.SysUser, error) {
	result := make([]db.SysUser, 0, len(f.users))
	for _, u := range f.users {
		result = append(result, u)
	}
	return result, nil
}

func (f *fakeQuerier) CountUsers(_ context.Context) (int64, error) {
	return int64(len(f.users)), nil
}

func (f *fakeQuerier) CreateUser(_ context.Context, arg db.CreateUserParams) (db.SysUser, error) {
	f.createID++
	u := db.SysUser{
		ID:           f.createID,
		Username:     arg.Username,
		PasswordHash: arg.PasswordHash,
		Nickname:     arg.Nickname,
		Email:        arg.Email,
		Phone:        arg.Phone,
		Status:       arg.Status,
	}
	f.users[u.ID] = u
	f.byName[u.Username] = u
	f.created = u
	return u, nil
}

func (f *fakeQuerier) UpdateUser(_ context.Context, _ db.UpdateUserParams) error {
	return nil
}

func (f *fakeQuerier) UpdateUserPassword(_ context.Context, arg db.UpdateUserPasswordParams) error {
	u, ok := f.users[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	u.PasswordHash = arg.PasswordHash
	f.users[arg.ID] = u
	return nil
}

func (f *fakeQuerier) DeleteUser(_ context.Context, id int64) error {
	delete(f.users, id)
	return nil
}

func (f *fakeQuerier) GetUserRoleIDs(_ context.Context, userID int64) ([]int64, error) {
	return f.roles[userID], nil
}

func (f *fakeQuerier) SetUserRoles(_ context.Context, userID int64) error {
	delete(f.roles, userID)
	return nil
}

func (f *fakeQuerier) AddUserRole(_ context.Context, arg db.AddUserRoleParams) error {
	f.roles[arg.UserID] = append(f.roles[arg.UserID], arg.RoleID)
	return nil
}

func TestCreate_DuplicateUsername(t *testing.T) {
	q := newFakeQuerier()
	q.byName["admin"] = db.SysUser{ID: 1, Username: "admin"}

	svc := NewService(q)
	_, err := svc.Create(context.Background(), CreateUserRequest{
		Username: "admin",
		Password: "password123",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, errcode.ErrUserExists)
}

func TestCreate_Success_PasswordHashed(t *testing.T) {
	q := newFakeQuerier()
	svc := NewService(q)

	resp, err := svc.Create(context.Background(), CreateUserRequest{
		Username: "newuser",
		Password: "secret123",
		Nickname: "New User",
		Status:   1,
		RoleIDs:  []int64{1, 2},
	})

	require.NoError(t, err)
	assert.Equal(t, "newuser", resp.Username)
	assert.Equal(t, "New User", resp.Nickname)
	assert.Equal(t, []int64{1, 2}, resp.RoleIDs)

	// Verify password was hashed with bcrypt.
	err = bcrypt.CompareHashAndPassword([]byte(q.created.PasswordHash), []byte("secret123"))
	assert.NoError(t, err)
}

func TestDelete_Self(t *testing.T) {
	q := newFakeQuerier()
	q.users[1] = db.SysUser{ID: 1, Username: "admin"}

	svc := NewService(q)
	err := svc.Delete(context.Background(), 1, 1)

	require.Error(t, err)
	assert.ErrorIs(t, err, errcode.ErrBadRequest)
}

func TestDelete_Success(t *testing.T) {
	q := newFakeQuerier()
	q.users[1] = db.SysUser{ID: 1, Username: "admin"}
	q.users[2] = db.SysUser{ID: 2, Username: "user2"}

	svc := NewService(q)
	err := svc.Delete(context.Background(), 2, 1)

	require.NoError(t, err)
	_, exists := q.users[2]
	assert.False(t, exists)
}

func TestResetPassword_Success(t *testing.T) {
	q := newFakeQuerier()
	q.users[1] = db.SysUser{ID: 1, Username: "admin", PasswordHash: "oldhash"}

	svc := NewService(q)
	err := svc.ResetPassword(context.Background(), 1, ResetPasswordRequest{Password: "newpass123"})

	require.NoError(t, err)

	// Verify the new password was hashed.
	err = bcrypt.CompareHashAndPassword([]byte(q.users[1].PasswordHash), []byte("newpass123"))
	assert.NoError(t, err)
}

func TestGetByID_NotFound(t *testing.T) {
	q := newFakeQuerier()
	svc := NewService(q)

	_, err := svc.GetByID(context.Background(), 999)

	require.Error(t, err)
	assert.ErrorIs(t, err, errcode.ErrUserNotFound)
}

func TestGetByID_Success(t *testing.T) {
	q := newFakeQuerier()
	q.users[1] = db.SysUser{ID: 1, Username: "admin", Nickname: "Admin"}
	q.roles[1] = []int64{1}

	svc := NewService(q)
	resp, err := svc.GetByID(context.Background(), 1)

	require.NoError(t, err)
	assert.Equal(t, int64(1), resp.ID)
	assert.Equal(t, "admin", resp.Username)
	assert.Equal(t, []int64{1}, resp.RoleIDs)
}
