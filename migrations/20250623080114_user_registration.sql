-- +goose Up
-- +goose StatementBegin
SELECT 'up SQL query';

CREATE TABLE employee (
    id SERIAL PRIMARY KEY,
    tg_name VARCHAR(255) NOT NULL,
    tg_id BIGINT NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT NOW(),
    is_blocked BOOLEAN DEFAULT FALSE
);

CREATE TABLE employee_requests (
    id SERIAL PRIMARY KEY,
    employee_id INT,
    created_at TIMESTAMP DEFAULT NOW(),
    status VARCHAR(20) DEFAULT 'pending'
);

CREATE UNIQUE INDEX idx_employee_tg_name ON employee(tg_name);
CREATE INDEX idx_employee_requests_employee_id ON employee_requests(employee_id);
CREATE INDEX idx_employee_requests_status ON employee_requests(status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
DROP INDEX IF EXISTS idx_employee_requests_employee_id ON employee_requests;

DROP INDEX IF EXISTS idx_employee_requests_status ON employee_requests;
DROP INDEX IF EXISTS idx_employee_tg_name ON employee;

DROP TABLE IF EXISTS employee_requests;

DROP TABLE IF EXISTS employee;
-- +goose StatementEnd
