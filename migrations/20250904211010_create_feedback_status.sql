-- +goose Up
ALTER TABLE feedback
    ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'new'
        CHECK (status IN ('new', 'in_progress', 'closed')),
    ADD COLUMN answer TEXT,
    ADD COLUMN chat_id BIGINT;

-- на случай если уже были записаны отзывы без chat_id
UPDATE feedback SET chat_id = 0 WHERE chat_id IS NULL;
-- и сделом делаем chat_id не null
ALTER TABLE feedback
    ALTER COLUMN chat_id SET NOT NULL;

-- +goose Down
ALTER TABLE feedback 
    DROP COLUMN status,
    DROP COLUMN answer,
    DROP COLUMN chat_id;
