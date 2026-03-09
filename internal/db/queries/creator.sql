-- name: GetCreatorByID :one
SELECT * FROM creator WHERE id = $1;

-- name: ListCreators :many
SELECT * FROM creator ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: CountCreators :one
SELECT count(*) FROM creator;

-- name: CreateCreator :one
INSERT INTO creator (username, nickname, avatar_url, phone, status)
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: UpdateCreatorStatus :exec
UPDATE creator SET status = $2, updated_at = now() WHERE id = $1;

-- name: IncrCreatorVideoCount :exec
UPDATE creator SET video_count = video_count + 1, updated_at = now() WHERE id = $1;

-- name: IncrCreatorPublishedCount :exec
UPDATE creator SET published_count = published_count + 1, updated_at = now() WHERE id = $1;
