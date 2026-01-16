-- name: GetUserByUsername :one
SELECT username FROM users 
WHERE username = $1;

-- name: CreateUser :one
INSERT INTO users (username, password)
VALUES ($1, $2)
RETURNING username;
