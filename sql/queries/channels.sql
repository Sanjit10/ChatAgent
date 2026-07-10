-- name: CreateChannel :one
INSERT INTO Channels (channel_id, channel_name)
VALUES (gen_random_uuid(), $1)
RETURNING *;
