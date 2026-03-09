-- name: GetUserByUsername :one
SELECT * FROM sys_user WHERE username = $1;

-- name: GetUserByID :one
SELECT * FROM sys_user WHERE id = $1;

-- name: ListUsers :many
SELECT * FROM sys_user ORDER BY id DESC LIMIT $1 OFFSET $2;

-- name: CountUsers :one
SELECT count(*) FROM sys_user;

-- name: CreateUser :one
INSERT INTO sys_user (username, password_hash, nickname, email, phone, status)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: UpdateUser :exec
UPDATE sys_user SET nickname = $2, email = $3, phone = $4, status = $5, updated_at = now()
WHERE id = $1;

-- name: UpdateUserPassword :exec
UPDATE sys_user SET password_hash = $2, updated_at = now() WHERE id = $1;

-- name: DeleteUser :exec
DELETE FROM sys_user WHERE id = $1;

-- name: GetUserRoleIDs :many
SELECT role_id FROM sys_user_role WHERE user_id = $1;

-- name: SetUserRoles :exec
DELETE FROM sys_user_role WHERE user_id = $1;

-- name: AddUserRole :exec
INSERT INTO sys_user_role (user_id, role_id) VALUES ($1, $2);
