-- name: GetOrCreateChannel :one
INSERT INTO Channels (channel_id, channel_name)
VALUES (gen_random_uuid(), $1)
ON CONFLICT (channel_name)
DO UPDATE SET channel_name = EXCLUDED.channel_name
RETURNING *;


-- name: GetChannelByID :one
-- Select all rows from 'Channels'
SELECT * FROM Channels
WHERE channel_id = $1;

-- name: GetChannelByName :one
SELECT * FROM Channels
WHERE channel_name = $1;
