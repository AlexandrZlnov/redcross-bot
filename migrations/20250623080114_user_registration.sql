-- +goose Up
-- +goose StatementBegin
-- Создаем таблицу employee
CREATE TABLE IF NOT EXISTS employee (
    id SERIAL PRIMARY KEY,
    tg_name VARCHAR(255) NOT NULL,
    tg_id BIGINT NOT NULL UNIQUE,
    is_blocked BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Создаем тип ENUM для статусов запросов
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'request_status') THEN
        CREATE TYPE request_status AS ENUM (
            'Pending',
            'Approved',
            'Denied',
            'Requested',
            'Granted',
            'Blocked'
        );
    END IF;
END$$;

-- Создаем таблицу employee_requests
CREATE TABLE IF NOT EXISTS employee_requests (
    id SERIAL PRIMARY KEY,
    tg_id BIGINT NOT NULL UNIQUE,
    tg_name VARCHAR(255) NOT NULL,
    request_info TEXT,
    status request_status DEFAULT 'Pending',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Индексы
CREATE UNIQUE INDEX IF NOT EXISTS idx_employee_tg_name ON employee(tg_name);
CREATE INDEX IF NOT EXISTS idx_employee_requests_employee_id ON employee_requests(tg_id);
CREATE INDEX IF NOT EXISTS idx_employee_requests_status ON employee_requests(status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Сначала удаляем индексы
DROP INDEX IF EXISTS idx_employee_requests_employee_id;
DROP INDEX IF EXISTS idx_employee_requests_status;
DROP INDEX IF EXISTS idx_employee_tg_name;

-- Сначала удаляем таблицу, которая использует ENUM
DROP TABLE IF EXISTS employee_requests;

-- Потом удаляем тип
DROP TYPE IF EXISTS request_status;

-- Потом оставшуюся таблицу
DROP TABLE IF EXISTS employee;
-- +goose StatementEnd
