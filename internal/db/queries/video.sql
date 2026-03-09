-- name: GetVideoByID :one
SELECT * FROM video WHERE id = $1;

-- name: ListVideos :many
SELECT v.*, c.nickname as creator_name FROM video v
JOIN creator c ON v.creator_id = c.id
ORDER BY v.created_at DESC LIMIT $1 OFFSET $2;

-- name: ListVideosByStatus :many
SELECT v.*, c.nickname as creator_name FROM video v
JOIN creator c ON v.creator_id = c.id
WHERE v.status = $3
ORDER BY v.created_at DESC LIMIT $1 OFFSET $2;

-- name: CountVideos :one
SELECT count(*) FROM video;

-- name: CountVideosByStatus :one
SELECT count(*) FROM video WHERE status = $1;

-- name: CreateVideo :one
INSERT INTO video (s3_key, file_url, file_name, file_size, mime_type, title, description,
    thumbnail_url, duration, tags, status, creator_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING *;

-- name: UpdateVideoStatus :exec
UPDATE video SET status = $2, updated_at = now() WHERE id = $1;
