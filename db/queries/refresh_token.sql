-- name: CreateRefreshToken :one
INSERT INTO refresh_token (token, user_id, created_at, updated_at, expires_at)
VALUES ($1, $2, NOW(), NOW(), $3)
RETURNING *;

-- name: RevokeToken :one
UPDATE refresh_token
SET revoked_at = $1, updated_at = NOW()
WHERE token=$2
RETURNING *;

-- name: GetRefreshToken :one
-- Select all rows from 'refresh_token'
SELECT *
FROM refresh_token
WHERE token=$1;
