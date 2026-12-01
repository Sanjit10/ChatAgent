-- name: CreateMessageBacklog :exec
INSERT INTO undelivered_messages (message_id, user_id)
SELECT sqlc.arg(message_id)::integer, user_id
FROM channel_membership
WHERE channel_id = sqlc.arg(channel_id)::uuid
  AND last_connected_at >= NOW() - INTERVAL '30 days'
ON CONFLICT (message_id, user_id) DO NOTHING;
