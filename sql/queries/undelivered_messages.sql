-- name: CreateUndeliveredMessage :one
INSERT INTO undelivered_messages (message_id, user_id)
VALUES ($1, $2)
RETURNING *;
