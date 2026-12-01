-- name: AddUser :exec
INSERT INTO users (name, password_hash, role) VALUES ($1, $2, $3);

-- name: RemoveUser :execrows
DELETE FROM users
WHERE name = $1 AND role IN ('user', 'admin');

-- name: GetUserForLogin :one
SELECT id, password_hash, role FROM users WHERE name = $1;

-- name: ListUsers :many
SELECT id, name, role FROM users ORDER BY id;

-- name: UpdatePassword :execrows
UPDATE users
SET password_hash = sqlc.arg(password_hash)
WHERE id = sqlc.arg(id)
  AND password_hash = sqlc.arg(current_hash)::text
  AND EXISTS (
      SELECT 1 FROM sessions
      WHERE sessions.user_id = users.id
        AND token_hash = sqlc.arg(token_hash)
        AND expires_at > now()
  );

-- name: GetUserPasswordHash :one
SELECT password_hash FROM users WHERE id = $1;

-- name: UpdateUserRole :execrows
UPDATE users
SET role = sqlc.arg(new_role)::user_role
WHERE id = sqlc.arg(id)
  AND (role, sqlc.arg(new_role)::user_role) IN (
      ('user', 'admin'),
      ('admin', 'user')
  );
