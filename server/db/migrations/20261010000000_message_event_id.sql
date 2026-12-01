-- +goose Up
-- Legacy messages retain their IDs and content and receive synthetic event IDs.
ALTER TABLE Messages ADD COLUMN event_id UUID NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE Messages ALTER COLUMN event_id DROP DEFAULT;
ALTER TABLE Messages ADD CONSTRAINT messages_event_id_key UNIQUE (event_id);

-- +goose Down
ALTER TABLE Messages DROP COLUMN event_id;
