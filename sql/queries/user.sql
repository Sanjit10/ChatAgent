-- name: CreateUser :one
INSERT INTO users (username, email, createdat, updatedat)
VALUES ($1, $2, NOW(), NOW())
RETURNING *;

