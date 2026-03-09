-- name: CreateOpLog :exec
INSERT INTO sys_op_log (user_id, username, nickname, module, action, method, path, ip,
    user_agent, request_body, status_code, duration_ms)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: ListOpLogs :many
SELECT * FROM sys_op_log ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: CountOpLogs :one
SELECT count(*) FROM sys_op_log;
