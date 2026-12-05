-- +goose Up
ALTER TABLE groups
    ADD COLUMN features JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD CONSTRAINT groups_features_chk CHECK (jsonb_typeof(features) = 'object');

UPDATE groups g
SET features = jsonb_build_object('farm', jsonb_build_object('clients_count', (
    SELECT count(DISTINCT a.client_id)
    FROM group_events ge
    JOIN login_events l ON l.event_id = ge.event_id
    JOIN accounts a ON a.id = l.account_id
    WHERE ge.group_id = g.id
)))
WHERE g.scheme = 'farm';

-- +goose Down
ALTER TABLE groups DROP COLUMN features;
