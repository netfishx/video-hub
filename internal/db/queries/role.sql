-- name: GetRoleByID :one
SELECT * FROM sys_role WHERE id = $1;

-- name: GetRoleByCode :one
SELECT * FROM sys_role WHERE code = $1;

-- name: ListRoles :many
SELECT * FROM sys_role ORDER BY sort, id;

-- name: CountRoles :one
SELECT count(*) FROM sys_role;

-- name: CreateRole :one
INSERT INTO sys_role (name, code, sort, status) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: UpdateRole :exec
UPDATE sys_role SET name = $2, code = $3, sort = $4, status = $5, updated_at = now()
WHERE id = $1;

-- name: DeleteRole :exec
DELETE FROM sys_role WHERE id = $1;

-- name: GetRoleMenuIDs :many
SELECT menu_id FROM sys_role_menu WHERE role_id = $1;

-- name: DeleteRoleMenus :exec
DELETE FROM sys_role_menu WHERE role_id = $1;

-- name: AddRoleMenu :exec
INSERT INTO sys_role_menu (role_id, menu_id) VALUES ($1, $2);

-- name: CountUsersByRoleID :one
SELECT count(*) FROM sys_user_role WHERE role_id = $1;

-- name: GetRolePermissions :many
SELECT m.perms FROM sys_role_menu rm
JOIN sys_menu m ON rm.menu_id = m.id
WHERE rm.role_id = $1 AND m.type = 3 AND m.status = 1 AND m.perms != '';

-- name: GetUserPermissions :many
SELECT DISTINCT m.perms FROM sys_user_role ur
JOIN sys_role_menu rm ON ur.role_id = rm.role_id
JOIN sys_role r ON ur.role_id = r.id
JOIN sys_menu m ON rm.menu_id = m.id
WHERE ur.user_id = $1 AND r.status = 1 AND m.type = 3 AND m.status = 1 AND m.perms != '';
