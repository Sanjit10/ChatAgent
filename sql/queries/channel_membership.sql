-- name: CreateChannelMembership :one
INSERT INTO channel_membership (channel_id, user_id)
VALUES ($1, $2)
RETURNING *;
