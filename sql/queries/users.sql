
-- name: CreateUser :one
INSERT INTO users(id,created_at, updated_at,name)
VALUES (gen_random_uuid(), $1, $2, $3)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users
WHERE name = $1;

-- name: DeleteUsers :exec
DELETE FROM users;

-- name: GetUsers :many
SELECT name FROM users;