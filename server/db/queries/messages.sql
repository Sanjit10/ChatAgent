-- name: CreateMessage :one
INSERT INTO Messages (event_id, channel_id, user_id, content)
VALUES ($1, $2, $3, $4)
ON CONFLICT (event_id) DO NOTHING
RETURNING *;

-- name: GetMessageByEventID :one
SELECT * FROM Messages WHERE event_id = $1;
