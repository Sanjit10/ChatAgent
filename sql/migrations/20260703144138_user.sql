-- +goose Up
-- Create a new table 'users' with a primary key and columns
CREATE TABLE users (
    UserID SERIAL PRIMARY KEY,
    UserName varchar(32) NOT NULL,
    Email varchar(255) UNIQUE NOT NULL,

    CreatedAt TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UpdatedAt TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE IF EXISTS users;
