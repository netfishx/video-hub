-- name: CountTodayPendingVideos :one
SELECT count(*) FROM video WHERE status = 1 AND created_at >= CURRENT_DATE;

-- name: CountTodayReviewed :one
SELECT count(*) FROM review_record WHERE created_at >= CURRENT_DATE;

-- name: CountTodayApproved :one
SELECT count(*) FROM review_record WHERE action = 'approve' AND created_at >= CURRENT_DATE;

-- name: CountVideosByStatusGroup :many
SELECT status, count(*) as count FROM video GROUP BY status;
