-- name: UpsertChannelMembership :one
INSERT INTO channel_membership (channel_id, user_id)
VALUES ($1, $2)
ON CONFLICT (channel_id, user_id)
DO UPDATE SET last_connected_at = NOW()
RETURNING *;

-- name: GetChannelMembers :many
SELECT *
FROM channel_membership
WHERE channel_id = $1
  AND last_connected_at >= NOW() - INTERVAL '30 days';
