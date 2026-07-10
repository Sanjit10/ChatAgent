-- name: CreateMessage :one
INSERT INTO Messages (channel_id, user_id, content)
VALUES ($1, $2, $3)
RETURNING *;
