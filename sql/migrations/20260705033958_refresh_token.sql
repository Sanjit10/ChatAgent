-- +goose Up
-- Create a new table 'refresh_token' with a primary key and columns
CREATE TABLE refresh_token (
    token TEXT PRIMARY KEY,
    user_id UUID NOT NULL,
    
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP NOT NULL,
    revoked_at TIMESTAMP ,

    CONSTRAINT fk_refresh_token_user
    FOREIGN KEY (user_id)
    REFERENCES Users(user_id)
    ON DELETE CASCADE
);

-- +goose Down
-- Drop an existing table 'refresh_token'
DROP TABLE IF EXISTS refresh_token;
