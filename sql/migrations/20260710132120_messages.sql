-- +goose Up
-- Create a new table 'Messages' with a primary key and columns
CREATE TABLE Messages (
    message_id SERIAL PRIMARY KEY,
    channel_id UUID NOT NULL,
    user_id UUID,
    content TEXT NOT NULL,
    sent_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_message_user
    FOREIGN KEY (user_id)
    REFERENCES Users(user_id)
    ON DELETE SET NULL,
    
    CONSTRAINT fk_message_channels
    FOREIGN KEY (channel_id)
    REFERENCES Channels(channel_id)
    ON DELETE CASCADE
);

-- Create an index on 'Messages' for better query performance
CREATE INDEX idx_channel_messsage
ON Messages (channel_id, message_id);

-- +goose Down
DROP TABLE IF EXISTS Messages;
