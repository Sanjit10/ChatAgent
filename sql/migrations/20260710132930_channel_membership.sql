-- +goose Up
-- Create a new table 'channel_membership' with a primary key and columns
CREATE TABLE channel_membership (
    channel_id UUID NOT NULL,
    user_id UUID NOT NULL,
    joined_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_connected_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_channel_membership_user
    FOREIGN KEY (user_id)
    REFERENCES Users(user_id)
    ON DELETE CASCADE,
    
    CONSTRAINT fk_channel_membership_channels
    FOREIGN KEY (channel_id)
    REFERENCES Channels(channel_id)
    ON DELETE CASCADE,

    PRIMARY KEY (channel_id, user_id)
);
-- Create an index on 'channel_membership' for better query performance
CREATE INDEX idx_channel_member
ON channel_membership (user_id, channel_id);

-- Create an index on 'channel_membership' for better query performance
CREATE INDEX idx_last_active_at
ON channel_membership (last_connected_at);


-- +goose Down
-- Drop an existing table 'channel_membership'
DROP TABLE channel_membership;
