INSERT INTO `user` (id, name, age, username, password_hash) VALUES
    (1, 'Alice', 24, 'alice', 'demo-placeholder'),
    (2, 'Bob',   25, 'bob',   'demo-placeholder'),
    (3, 'Carol', 23, 'carol', 'demo-placeholder'),
    (4, 'Dave',  26, 'dave',  'demo-placeholder');

INSERT INTO conversation
    (id, user_id_low, user_id_high, last_active_at) VALUES
    (1, 1, 2, '2026-12-10 09:02:00'),
    (2, 2, 3, '2026-12-10 10:00:00'),
    (3, 1, 4, '2026-12-10 11:00:00');

INSERT INTO message
    (conversation_id, sender_id, receiver_id, content, created_at) VALUES
    (1, 1, 2, 'Hi Bob',       '2026-12-10 09:00:00'),
    (1, 2, 1, 'Hi Alice',     '2026-12-10 09:02:00'),
    (1, 2, 1, 'Are you free?', '2026-12-10 09:02:00'),
    (2, 3, 2, 'Morning Bob',  '2026-12-10 10:00:00'),
    (3, 4, 1, 'Morning Alice','2026-12-10 11:00:00');