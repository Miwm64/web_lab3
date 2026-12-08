-- name: AddSession :execrows
INSERT INTO sessions (token_hash, user_id, expires_at)
SELECT
    sqlc.arg(token_hash)::bytea,
    users.id,
    sqlc.arg(expires_at)::timestamptz
FROM users
WHERE users.id = sqlc.arg(user_id)::bigint
  AND users.password_hash = sqlc.arg(password_hash)::text
    FOR SHARE OF users;

-- name: GetUserForSession :one
SELECT users.id, users.name, users.role
FROM sessions
JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = $1 AND sessions.expires_at > now();

-- name: RemoveSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: RemoveUserSessions :exec
DELETE FROM sessions WHERE user_id = $1;

-- name: RemoveExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at <= now();
