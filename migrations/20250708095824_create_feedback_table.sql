-- +goose Up
-- +goose StatementBegin
CREATE TABLE feedback (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(100) NOT NULL,
    message TEXT NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('review', 'question', 'problem')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_feedback_username ON feedback(username);
CREATE INDEX idx_feedback_type ON feedback(type);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX idx_feedback_type;
DROP INDEX idx_feedback_username;
DROP TABLE feedback;
-- +goose StatementEnd