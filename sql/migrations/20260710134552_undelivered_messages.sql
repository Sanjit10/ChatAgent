-- +goose Up
-- Create a new table 'undelivered_messages' with a primary key and columns
CREATE TABLE undelivered_messages (
    message_id INTEGER NOT NULL,
    user_id UUID NOT NULL,

    CONSTRAINT fk_undelivered_messages_user
    FOREIGN KEY (user_id)
    REFERENCES Users(user_id)
    ON DELETE CASCADE,
    
    CONSTRAINT fk_undelivered_messages_message
    FOREIGN KEY (message_id)
    REFERENCES Messages(message_id)
    ON DELETE CASCADE,

    PRIMARY KEY (message_id, user_id)
);

-- Create an index on 'undelivered_messages' for better query performance
CREATE INDEX idx_user_messages
ON undelivered_messages (user_id)
INCLUDE (message_id);

-- +goose Down
DROP TABLE IF EXISTS undelivered_messages;
