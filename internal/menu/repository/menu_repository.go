package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"rrc-bot/internal/config"
	"rrc-bot/internal/logger"
	"rrc-bot/internal/menu/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MenuRepo struct {
	db *pgxpool.Pool
}

func NewMenuRepo(cfg *config.Config) *MenuRepo {
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.DBName,
	)

	db, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		panic(fmt.Errorf("failed to connect to menu repo db: %w", err))
	}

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
			id, parent_id, prev_id, next_id, title, description, text_content, link, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err = tx.Exec(
		ctx,
		query,
		sectionID,
		params.ParentID,
		params.PrevID,
		params.NextID,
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
		PrevID:      params.PrevID,
		NextID:      params.NextID,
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

func (r *MenuRepo) UpdateMenuSection(ctx context.Context, id uuid.UUID, params models.MenuSectionUpdateParams) (*models.MenuSection, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		logger.Error("failed to begin transaction", err, "method", "UpdateMenuSection")
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	setParts := []string{}
	args := []interface{}{}
	argIndex := 1

	if params.Title != nil {
		setParts = append(setParts, fmt.Sprintf("title = $%d", argIndex))
		args = append(args, *params.Title)
		argIndex++
	}
	if params.Description != nil {
		setParts = append(setParts, fmt.Sprintf("description = $%d", argIndex))
		args = append(args, *params.Description)
		argIndex++
	}
	if params.TextContent != nil {
		setParts = append(setParts, fmt.Sprintf("text_content = $%d", argIndex))
		args = append(args, *params.TextContent)
		argIndex++
	}
	if params.Link != nil {
		setParts = append(setParts, fmt.Sprintf("link = $%d", argIndex))
		args = append(args, *params.Link)
		argIndex++
	}

	now := time.Now().UTC()
	setParts = append(setParts, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, now)
	argIndex++

	if len(setParts) > 0 {
		query := fmt.Sprintf(`
			UPDATE menu_sections
			SET %s
			WHERE id = $%d
		`, strings.Join(setParts, ", "), argIndex)
		args = append(args, id)

		if _, err := tx.Exec(ctx, query, args...); err != nil {
			logger.Error("failed to update menu section", err, "method", "UpdateMenuSection", "section_id", id)
			return nil, fmt.Errorf("failed to update menu section: %w", err)
		}
	}

	if params.Tags != nil && len(*params.Tags) > 0 {
		tagIDs, err := r.getOrCreateTagIDs(ctx, tx, *params.Tags)
		if err != nil {
			logger.Error("failed to get or create tag IDs", err, "method", "UpdateMenuSection", "section_id", id)
			return nil, err
		}

		if err := r.linkTagsToSection(ctx, tx, id, tagIDs); err != nil {
			logger.Error("failed to link new tags to section", err, "method", "UpdateMenuSection", "section_id", id)
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		logger.Error("failed to commit update transaction", err, "method", "UpdateMenuSection", "section_id", id)
		return nil, fmt.Errorf("failed to commit update: %w", err)
	}

	return &models.MenuSection{
		ID:        id,
		UpdatedAt: now,
	}, nil
}

func (r *MenuRepo) GetSubsections(ctx context.Context, parentID uuid.UUID) ([]*models.MenuSection, error) {
	query := `
		SELECT id, parent_id, prev_id, next_id, title, description, text_content, link, created_at, updated_at
		FROM menu_sections
		WHERE parent_id = $1
		ORDER BY created_at
	`

	rows, err := r.db.Query(ctx, query, parentID)
	if err != nil {
		logger.Error("failed to get subsections", err, "method", "GetSubsections", "parent_id", parentID)
		return nil, fmt.Errorf("failed to get subsections: %w", err)
	}
	defer rows.Close()

	var subsections []*models.MenuSection

	for rows.Next() {
		var section models.MenuSection
		err := rows.Scan(
			&section.ID,
			&section.ParentID,
			&section.PrevID,
			&section.NextID,
			&section.Title,
			&section.Description,
			&section.TextContent,
			&section.Link,
			&section.CreatedAt,
			&section.UpdatedAt,
		)
		if err != nil {
			logger.Error("failed to scan subsection", err, "method", "GetSubsections")
			return nil, fmt.Errorf("failed to scan subsection: %w", err)
		}
		subsections = append(subsections, &section)
	}

	return subsections, nil
}
