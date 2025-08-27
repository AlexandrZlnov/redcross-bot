package repository

import (
	"context"
	"fmt"
	"time"

	"rrc-bot/internal/config"
	"rrc-bot/internal/feedback/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FeedbackRepo struct {
	db *pgxpool.Pool
}

const query = `
		INSERT INTO feedback (id, username, message, type, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING id, created_at
	`

func NewFeedbackRepo(db *pgxpool.Pool) *FeedbackRepo {
	return &FeedbackRepo{db: db}
}

func InitPgxPool(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Postgres.Host, cfg.Postgres.Port, cfg.Postgres.User, cfg.Postgres.Password, cfg.Postgres.DBName)
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database with pgx:%w", err)
	}
	return db, nil
}
func (r *FeedbackRepo) CreateFeedback(ctx context.Context, params models.FeedbackCreateParams) (*models.Feedback, error) {

	id := uuid.New()

	var createdAt time.Time
	err := r.db.QueryRow(
		ctx,
		query,
		id,
		params.Username,
		params.Message,
		params.Type,
	).Scan(&id, &createdAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create feedback: %w", err)
	}

	return &models.Feedback{
		ID:        id.String(),
		Username:  params.Username,
		Message:   params.Message,
		Type:      params.Type,
		CreatedAt: createdAt,
	}, nil
}
