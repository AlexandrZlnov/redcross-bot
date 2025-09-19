package repository

import (
	"database/sql"

	"rrc-bot/internal/logger"
)

type EmployeeRepositoryPostgres struct {
	db *sql.DB
}

func NewEmployeeRepositoryPostgres(db *sql.DB) *EmployeeRepositoryPostgres {
	logger.Debug("Initializing EmployeeRepositoryPostgres with database connection")

	return &EmployeeRepositoryPostgres{db: db}
}
