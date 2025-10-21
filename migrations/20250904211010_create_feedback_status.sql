-- +goose Up
-- +goose StatementBegin
ALTER TABLE feedback
    ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'new'
        CHECK (status IN ('new', 'in_progress', 'closed')),
    ADD COLUMN answer TEXT,
    ADD COLUMN chat_id BIGINT;

UPDATE feedback SET chat_id = 0 WHERE chat_id IS NULL;

ALTER TABLE feedback
    ALTER COLUMN chat_id SET NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE feedback
    DROP COLUMN chat_id,
    DROP COLUMN answer,
    DROP COLUMN status;
-- +goose StatementEnd