-- +goose Up
ALTER TABLE groups
    ADD COLUMN decided_by_login TEXT,
    ADD COLUMN decided_by_name TEXT;

UPDATE groups
SET
    decided_by_login = 'unknown',
    decided_by_name = 'unknown'
    WHERE decided_at IS NOT NULL;

ALTER TABLE groups
DROP CONSTRAINT groups_decision_fields_chk,
    ADD CONSTRAINT groups_decision_fields_chk CHECK (
        (decided_at IS NULL) = (decision_comment IS NULL)
        AND (decided_at IS NULL) = (decided_by_login IS NULL)
        AND (decided_at IS NULL) = (decided_by_name IS NULL)
    );

-- +goose Down
ALTER TABLE groups
DROP CONSTRAINT groups_decision_fields_chk,
    ADD CONSTRAINT groups_decision_fields_chk CHECK (
        (decided_at IS NULL) = (decision_comment IS NULL)
    ),
    DROP COLUMN IF EXISTS decided_by_login,
    DROP COLUMN IF EXISTS decided_by_name;
