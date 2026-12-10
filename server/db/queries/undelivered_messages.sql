-- name: CreateMessageBacklog :exec
INSERT INTO undelivered_messages (message_id, user_id)
SELECT sqlc.arg(message_id)::integer, user_id
FROM channel_membership
WHERE channel_id = sqlc.arg(channel_id)::uuid
  AND last_connected_at >= NOW() - INTERVAL '30 days'
ON CONFLICT (message_id, user_id) DO NOTHING;

-- name: ConfirmDelivery :exec
DELETE FROM undelivered_messages
WHERE message_id = sqlc.arg(message_id) AND user_id = sqlc.arg(user_id);

-- name: ListBacklog :many
SELECT m.message_id, m.event_id, m.user_id AS sender_id,
       COALESCE(u.user_name, '[deleted user]') AS sender_name,
       m.channel_id, m.content, m.sent_at
FROM undelivered_messages AS backlog
JOIN messages AS m USING (message_id)
LEFT JOIN users AS u ON u.user_id = m.user_id
WHERE backlog.user_id = sqlc.arg(user_id)
  AND m.channel_id = sqlc.arg(channel_id)
  AND m.message_id > sqlc.arg(since_id)
ORDER BY m.message_id
LIMIT sqlc.arg(page_size);

-- name: AcknowledgeBacklog :exec
DELETE FROM undelivered_messages AS backlog USING messages AS m
WHERE backlog.message_id = m.message_id
  AND backlog.user_id = sqlc.arg(user_id)
  AND m.channel_id = sqlc.arg(channel_id)
  AND backlog.message_id = ANY(sqlc.arg(message_ids)::integer[]);
