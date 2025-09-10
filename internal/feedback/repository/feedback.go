package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"rrc-bot/internal/config"
	"rrc-bot/internal/feedback/models"

	"github.com/google/uuid"
)

type FeedbackRepo struct {
	db *sql.DB
}

const query = `
		INSERT INTO feedback (id, username, message, type, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING created_at
	`

const listQuery = `
		SELECT id, username, message, type, created_at
		FROM feedback
		ORDER BY created_at DESC
		LIMIT $1
	`

func NewFeedbackRepo(db *sql.DB) *FeedbackRepo {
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
	err := r.db.QueryRowContext(
		ctx,
		query,
		id,
		params.Username,
		params.Message,
		params.Type,
	).Scan(&createdAt)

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

func (r *FeedbackRepo) ListFeedbacks(ctx context.Context, limit int) ([]models.Feedback, error) {

	rows, err := r.db.QueryContext(ctx, listQuery, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list feedbacks: %w", err)
	}
	defer rows.Close()

	var feedbacks []models.Feedback
	for rows.Next() {
		var fb models.Feedback
		var typ string
		if err := rows.Scan(&fb.ID, &fb.Username, &fb.Message, &typ, &fb.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan feedback: %w", err)
		}
		fb.Type = models.FeedbackType(typ)
		feedbacks = append(feedbacks, fb)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return feedbacks, nil
}
