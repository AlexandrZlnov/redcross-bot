-- +goose Up
-- +goose StatementBegin
CREATE TABLE employee (
    id SERIAL PRIMARY KEY,
    tg_name VARCHAR(255) NOT NULL,
    tg_id BIGINT NOT NULL UNIQUE,
    is_blocked BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TYPE request_status AS ENUM (
    'Pending',
    'Approved',
    'Denied',
    'Requested',
    'Granted',
    'Blocked'
);

CREATE TABLE employee_requests (
    id SERIAL PRIMARY KEY,
    tg_id BIGINT NOT NULL UNIQUE,
    tg_name VARCHAR(255) NOT NULL,
    request_info text,
    status request_status DEFAULT 'Pending',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_employee_tg_name ON employee(tg_name);
CREATE INDEX idx_employee_requests_employee_id ON employee_requests(tg_id);
CREATE INDEX idx_employee_requests_status ON employee_requests(status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_employee_requests_employee_id;

DROP INDEX IF EXISTS idx_employee_requests_status;
DROP INDEX IF EXISTS idx_employee_tg_name;

DROP TYPE IF EXISTS request_status;

DROP TABLE IF EXISTS employee_requests;

DROP TABLE IF EXISTS employee;
-- +goose StatementEnd
