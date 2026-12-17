-- +goose Up
ALTER TABLE groups
    ADD COLUMN decided_by_login TEXT,
    ADD COLUMN decided_by_name TEXT;

-- +goose Down
ALTER TABLE groups
    DROP COLUMN IF EXISTS decided_by_login,
    DROP COLUMN IF EXISTS decided_by_name;
