-- name: CreateUser :one
INSERT INTO Users (user_name, email, password_hash, user_id, created_at, updated_at)
VALUES ($1, $2, $3, gen_random_uuid(), NOW(), NOW())
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM Users
WHERE email = $1;

-- name: GetUserByID :one
SELECT * FROM Users
WHERE user_id = $1;
