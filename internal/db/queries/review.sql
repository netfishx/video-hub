-- name: ListPendingVideos :many
SELECT v.*, c.nickname as creator_name FROM video v
JOIN creator c ON v.creator_id = c.id
WHERE v.status = 1
ORDER BY v.created_at ASC LIMIT $1 OFFSET $2;

-- name: CountPendingVideos :one
SELECT count(*) FROM video WHERE status = 1;

-- name: CreateReviewRecord :one
INSERT INTO review_record (video_id, reviewer_id, action, reason)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: ListReviewRecordsByVideoID :many
SELECT rr.*, su.nickname as reviewer_name FROM review_record rr
JOIN sys_user su ON rr.reviewer_id = su.id
WHERE rr.video_id = $1
ORDER BY rr.created_at DESC;
