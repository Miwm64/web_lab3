-- name: AddSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3);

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
