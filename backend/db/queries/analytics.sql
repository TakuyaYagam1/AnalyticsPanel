-- name: ListVideos :many
SELECT id, title
FROM videos
WHERE author_id = sqlc.arg(author_id)
ORDER BY id ASC;

-- name: GetVideoStatistics :one
SELECT
    v.id AS video_id,
    v.title,
    vs.views_total,
    vs.likes_total,
    vs.views_by_day
FROM videos AS v
JOIN video_statistics AS vs ON vs.video_id = v.id
WHERE v.id = sqlc.arg(video_id)
  AND v.author_id = sqlc.arg(author_id)
LIMIT 1;
