-- +goose Up
-- Create a new table 'Users' with a primary key and columns
CREATE TABLE Users (
    user_id UUID PRIMARY KEY,
    user_name varchar(32) NOT NULL,
    email varchar(255) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL DEFAULT 'unset',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE IF EXISTS Users;
