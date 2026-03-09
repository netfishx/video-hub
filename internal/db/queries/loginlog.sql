-- name: CreateLoginLog :exec
INSERT INTO sys_login_log (username, ip, user_agent, status, message)
VALUES ($1, $2, $3, $4, $5);

-- name: ListLoginLogs :many
SELECT * FROM sys_login_log ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: CountLoginLogs :one
SELECT count(*) FROM sys_login_log;
