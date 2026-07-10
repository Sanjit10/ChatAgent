-- +goose Up
-- Create a new table 'Channels' with a primary key and columns
CREATE TABLE Channels (
    channel_id UUID PRIMARY KEY,
    channel_name TEXT UNIQUE NOT NULL
);

-- +goose Down
-- Drop an existing table 'Channels'
DROP TABLE IF EXISTS Channels;
