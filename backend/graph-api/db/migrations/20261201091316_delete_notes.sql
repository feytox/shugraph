-- +goose Up
DROP TABLE IF EXISTS notes;

-- +goose Down
CREATE TABLE notes (
                       id UUID PRIMARY KEY,
                       text TEXT NOT NULL,
                       created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
