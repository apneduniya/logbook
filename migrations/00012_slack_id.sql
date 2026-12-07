-- +goose Up
ALTER TABLE users ADD COLUMN slack_id text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE users DROP COLUMN slack_id;
