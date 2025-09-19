-- +goose Up
-- +goose StatementBegin
-- Table audit_logs
CREATE TABLE audit_logs (
                            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                            user_id UUID,
                            action VARCHAR(100) NOT NULL,
                            query_text TEXT,
                            result_count INTEGER DEFAULT 0,
                            created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Indexes for audit_logs
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);
CREATE INDEX idx_audit_logs_query_text ON audit_logs(query_text);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX idx_audit_logs_query_text;
DROP INDEX idx_audit_logs_created_at;
DROP INDEX idx_audit_logs_action;
DROP INDEX idx_audit_logs_user_id;
DROP TABLE audit_logs;
-- +goose StatementEnd