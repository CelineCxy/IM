CREATE TABLE message (
    id BIGINT NOT NULL AUTO_INCREMENT,
    conversation_id BIGINT NOT NULL,
    sender_id BIGINT NOT NULL,
    receiver_id BIGINT NOT NULL,
    content TEXT NOT NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),

    PRIMARY KEY (id),
    KEY idx_message_conversation_time (conversation_id,created_at,id),
    KEY idx_message_sender_time (sender_id,created_at,id),
    KEY idx_message_receiver_time (receiver_id,created_at,id),

    CONSTRAINT fk_message_conversation
        FOREIGN KEY (conversation_id) REFERENCES conversation (id),
    CONSTRAINT fk_message_sender
        FOREIGN KEY (sender_id) REFERENCES `user` (id),
    CONSTRAINT fk_message_receiver
        FOREIGN KEY (receiver_id) REFERENCES `user` (id)
) ENGINE=InnoDB;
