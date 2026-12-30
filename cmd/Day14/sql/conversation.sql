CREATE TABLE conversation(
    id             BIGINT      NOT NULL AUTO_INCREMENT,
    user_id_low    BIGINT      NOT NULL,
    user_id_high   BIGINT      NOT NULL,
    last_active_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uk_conversation_pair (user_id_low, user_id_high),
    KEY idx_conversation_low_active (user_id_low, last_active_at, id),
    KEY idx_conversation_high_active (user_id_high, last_active_at, id),

    CONSTRAINT chk_conversation_user_order
        CHECK (user_id_low < user_id_high),
    CONSTRAINT fk_conversation_user_low
        FOREIGN KEY (user_id_low) REFERENCES `user` (id),
    CONSTRAINT fk_conversation_user_high
        FOREIGN KEY (user_id_high) REFERENCES `user` (id)
) ENGINE=InnoDB;