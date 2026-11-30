-- name: AddUser :exec
INSERT INTO users (name, password_hash) VALUES ($1, $2);

-- name: RemoveUser :exec
DELETE FROM users WHERE name = $1;

-- name: GetPasswordHash :one
SELECT password_hash FROM users WHERE name = $1;