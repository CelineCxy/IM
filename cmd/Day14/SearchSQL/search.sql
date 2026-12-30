SELECT 
    c.id AS conversation_id,
    u1.name AS user1,
    u2.name AS user2,
    c.last_active_at
FROM conversation c
JOIN `user` u1 ON c.user_id_low = u1.id
JOIN `user` u2 ON c.user_id_high = u2.id
WHERE c.user_id_low = 1 OR c.user_id_high = 1
ORDER BY c.last_active_at DESC,c.id DESC
LIMIT 20;


SELECT
    m.id AS message_id,
    m.sender_id,
    sender.name AS sender_name,
    m.receiver_id,
    receiverer.name AS receiverer_name,
    m.content,
    m.created_at
FROM message m
JOIN `user` sender ON m.sender_id = sender.id
JOIN `user` receiver ON m.receiver_id = receiver.id
WHERE m.conversation_id = 1
ORDER BY m.created_at DESC,m.id DESC
LIMIT 50

SELECT
    m.id AS message_id,
    m.conversation_id,
    sender.name AS sender_name,
    receiverer.name AS receiverer_name,
    m.content,
    m.created_at
FROM message m
JOIN `user` sender ON m.sender_id = sender.id
JOIN `user` receiver ON m.receiver_id = receiver.id
WHERE (m.sender_id = 1 OR m.receiver_id = 1)
    AND m.created_at >= '2026-12-10 00:00:00'
    AND m.created_at <  '2026-12-11 00:00:00'
ORDER BY m.created_at DESC, m.id DESC;