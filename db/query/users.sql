-- name: CreateUser :one
INSERT INTO users (
    username,
    password_hash
) VALUES (
    $1, $2
) RETURNING *;

-- name: GetUser :one
SELECT id, username, password_hash, created_at 
FROM users
WHERE username = $1 LIMIT 1;