package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"rrc-bot/internal/logger"
	"rrc-bot/internal/menu/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MenuRepo struct {
	db *pgxpool.Pool
}

func NewMenuRepo(db *pgxpool.Pool) *MenuRepo {
	return &MenuRepo{db: db}
}

func (r *MenuRepo) CreateMenuSection(ctx context.Context, params models.MenuSectionCreateParams) (*models.MenuSection, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		logger.Error("failed to begin transaction", err, "method", "CreateMenuSection")
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	sectionID := uuid.New()
	now := time.Now().UTC()

	query := `
		INSERT INTO menu_sections (
			id, parent_id, title, description, text_content, link, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err = tx.Exec(
		ctx,
		query,
		sectionID,
		params.ParentID,
		params.Title,
		params.Description,
		params.TextContent,
		params.Link,
		now,
		now,
	)
	if err != nil {
		logger.Error("failed to insert menu section", err, "method", "CreateMenuSection")
		return nil, fmt.Errorf("failed to insert menu section: %w", err)
	}

	if len(params.Tags) > 0 {
		tagIDs, err := r.getOrCreateTagIDs(ctx, tx, params.Tags)
		if err != nil {
			logger.Error("failed to get or create tag IDs", err, "method", "CreateMenuSection")
			return nil, err
		}

		if err := r.linkTagsToSection(ctx, tx, sectionID, tagIDs); err != nil {
			logger.Error("failed to link tags to section", err, "method", "CreateMenuSection")
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		logger.Error("failed to commit transaction", err, "method", "CreateMenuSection")
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &models.MenuSection{
		ID:          sectionID,
		ParentID:    params.ParentID,
		Title:       params.Title,
		Description: params.Description,
		TextContent: params.TextContent,
		Link:        params.Link,
		CreatedAt:   now,
		UpdatedAt:   now,
		Tags:        params.Tags,
	}, nil
}

func (r *MenuRepo) getOrCreateTagIDs(ctx context.Context, tx pgx.Tx, tags []string) ([]int, error) {
	ids := make([]int, 0, len(tags))
	query := `
		INSERT INTO tags (name) 
		SELECT unnest($1::varchar[])
		ON CONFLICT (name) DO NOTHING
		RETURNING id
	`
	rows, err := tx.Query(ctx, query, tags)
	if err != nil {
		logger.Error("failed to insert tags", err, "method", "getOrCreateTagIDs")
		return nil, fmt.Errorf("failed to insert tags: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			logger.Error("failed to scan tag ID", err, "method", "getOrCreateTagIDs")
			return nil, fmt.Errorf("failed to scan tag ID: %w", err)
		}
		ids = append(ids, id)
	}

	if len(ids) < len(tags) {
		// Получаем недостающие ID
		query = "SELECT id FROM tags WHERE name = ANY($1)"
		rows, err = tx.Query(ctx, query, tags)
		if err != nil {
			logger.Error("failed to get tag IDs", err, "method", "getOrCreateTagIDs")
			return nil, fmt.Errorf("failed to get tag IDs: %w", err)
		}
		defer rows.Close()

		ids = make([]int, 0, len(tags))
		for rows.Next() {
			var id int
			if err := rows.Scan(&id); err != nil {
				logger.Error("failed to scan existing tag ID", err, "method", "getOrCreateTagIDs")
				return nil, fmt.Errorf("failed to scan existing tag ID: %w", err)
			}
			ids = append(ids, id)
		}
	}

	if len(ids) != len(tags) {
		logger.Error("tag count mismatch after processing", errors.New("tag count mismatch"), "method", "getOrCreateTagIDs")
		return nil, errors.New("tag count mismatch after processing")
	}

	return ids, nil
}

func (r *MenuRepo) linkTagsToSection(ctx context.Context, tx pgx.Tx, sectionID uuid.UUID, tagIDs []int) error {
	query := `
		INSERT INTO menu_section_tags (section_id, tag_id)
		SELECT $1, unnest($2::int[])
	`
	_, err := tx.Exec(ctx, query, sectionID, tagIDs)
	if err != nil {
		logger.Error("failed to link tags to section", err, "method", "linkTagsToSection")
		return fmt.Errorf("failed to link tags to section: %w", err)
	}
	return nil
}
