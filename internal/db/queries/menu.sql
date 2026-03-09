-- name: GetMenuByID :one
SELECT * FROM sys_menu WHERE id = $1;

-- name: ListMenus :many
SELECT * FROM sys_menu ORDER BY sort, id;

-- name: CreateMenu :one
INSERT INTO sys_menu (parent_id, name, type, path, icon, sort, perms, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING *;

-- name: UpdateMenu :exec
UPDATE sys_menu SET parent_id = $2, name = $3, type = $4, path = $5, icon = $6,
    sort = $7, perms = $8, status = $9, updated_at = now()
WHERE id = $1;

-- name: DeleteMenu :exec
DELETE FROM sys_menu WHERE id = $1;

-- name: CountChildMenus :one
SELECT count(*) FROM sys_menu WHERE parent_id = $1;

-- name: CountRoleMenusByMenuID :one
SELECT count(*) FROM sys_role_menu WHERE menu_id = $1;
