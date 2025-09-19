package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"rrc-bot/internal/feedback/models"

	"github.com/google/uuid"
)

type FeedbackRepo struct {
	db *sql.DB
}

const (
	query = `
		INSERT INTO feedback (id, username, chat_id, message, type, status, created_at)
		VALUES ($1, $2, $3, $4, $5, 'new', NOW())
		RETURNING id, created_at, status
	`

	listQuery = `
		SELECT id, username, message, type, created_at
		FROM feedback
		ORDER BY created_at DESC
		LIMIT $1
	`
	querySetStatus       = "UPDATE feedback SET status = $1 WHERE id = $2"
	querySetAnswer       = "UPDATE feedback SET answer = $1 WHERE id = $2"
	queryGetFeedbackByID = `
		SELECT id, username, message, type, status, chat_id, answer 
		FROM feedback 
		WHERE id = $1`
)

func NewFeedbackRepo(db *sql.DB) *FeedbackRepo {
	return &FeedbackRepo{db: db}
}

func (r *FeedbackRepo) CreateFeedback(ctx context.Context, params models.FeedbackCreateParams) (*models.Feedback, error) {

	id := uuid.New()

	var createdAt time.Time
	err := r.db.QueryRowContext(
		ctx,
		query,
		id,
		params.Username,
		params.ChatID,
		params.Message,
		params.Type,
	).Scan(&id, &createdAt, &params.Status)

	if err != nil {
		return nil, fmt.Errorf("failed to create feedback: %w", err)
	}

	return &models.Feedback{
		ID:        id.String(),
		Username:  params.Username,
		ChatID:    params.ChatID,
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

func (r *FeedbackRepo) UpdateFeedbackStatus(ctx context.Context, id string, status models.FeedbackStatus) error {
	_, err := r.db.ExecContext(
		ctx,
		querySetStatus,
		status,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to update feedback status: %w", err)
	}
	return nil
}

func (r *FeedbackRepo) UpdateFeedbackAnswer(ctx context.Context, id string, answer *string) error {
	_, err := r.db.ExecContext(
		ctx,
		querySetAnswer,
		*answer,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to update feedback answer: %w", err)
	}
	return nil
}

func (r *FeedbackRepo) GetFeedbackByID(ctx context.Context, id string) (*models.Feedback, error) {
	row := r.db.QueryRowContext(ctx, queryGetFeedbackByID, id)

	var fb models.Feedback
	err := row.Scan(
		&fb.ID,
		&fb.Username,
		&fb.Message,
		&fb.Type,
		&fb.Status,
		&fb.ChatID,
		&fb.Answer,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get feedback by id: %w", err)
	}

	return &fb, nil
}
