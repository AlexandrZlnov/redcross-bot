package repository

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"

	"rrc-bot/internal/config"
)

type PostgresMenuBlockRepository struct {
	db *sql.DB
}

func NewPostgresMenuBlockRepository(db *sql.DB) *PostgresMenuBlockRepository {
	return &PostgresMenuBlockRepository{db: db}
}

func InitPg(ctx context.Context, cfg *config.Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Postgres.Host, cfg.Postgres.Port, cfg.Postgres.User, cfg.Postgres.Password, cfg.Postgres.DBName)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Postgres: %w", err)
	}

	return db, nil
}
