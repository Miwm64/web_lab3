-- name: AddHit :one
INSERT INTO hits (user_id, area_version_id, x, y, r, is_hit)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, user_id, area_version_id, x, y, r, is_hit, checked_at;

-- name: AddHits :copyfrom
INSERT INTO hits (user_id, area_version_id, x, y, r, is_hit)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: ListUserHits :many
SELECT id, user_id, area_version_id, x, y, r, is_hit, checked_at
FROM hits
WHERE user_id = sqlc.arg(user_id)
  AND (sqlc.narg(area_version_id)::bigint IS NULL OR area_version_id = sqlc.narg(area_version_id))
  AND (sqlc.narg(is_hit)::boolean IS NULL OR is_hit = sqlc.narg(is_hit))
  AND (sqlc.narg(checked_from)::timestamptz IS NULL OR checked_at >= sqlc.narg(checked_from))
  AND (sqlc.narg(checked_until)::timestamptz IS NULL OR checked_at < sqlc.narg(checked_until))
ORDER BY
    CASE WHEN sqlc.arg(oldest_first)::boolean THEN checked_at END ASC,
    CASE WHEN sqlc.arg(oldest_first)::boolean THEN id END ASC,
    checked_at DESC,
    id DESC
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: ReserveHitRequest :execrows
INSERT INTO hit_requests (user_id, key, request_hash)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, key) DO NOTHING;

-- name: GetHitRequest :one
SELECT request_hash, response
FROM hit_requests
WHERE user_id = $1 AND key = $2;

-- name: CompleteHitRequest :exec
UPDATE hit_requests SET response = $3 WHERE user_id = $1 AND key = $2;
