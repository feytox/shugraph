-- +goose Up
CREATE TABLE ring_round_transfers (
    group_id     UUID    NOT NULL,
    event_id     TEXT    NOT NULL,
    round_number INTEGER NOT NULL,
    position     INTEGER NOT NULL,

    PRIMARY KEY (group_id, event_id),
    FOREIGN KEY (group_id, event_id) REFERENCES group_events (group_id, event_id) ON DELETE CASCADE,
    CONSTRAINT ring_round_transfers_position_unq UNIQUE (group_id, round_number, position)
);

-- +goose Down
DROP TABLE IF EXISTS ring_round_transfers;
