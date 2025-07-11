package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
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

	var prevID *uuid.UUID
	var nextID *uuid.UUID

	if params.ParentID != nil {
		prevID, nextID, err = r.determinePrevNext(ctx, tx, *params.ParentID)
		if err != nil {
			return nil, err
		}
	}

	query := `
		INSERT INTO menu_sections (
			id, parent_id, title, description, text_content, link, created_at, updated_at, prev_id, next_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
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
		prevID,
		nextID,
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

	if prevID != nil {
		query = `
		UPDATE menu_sections 
		SET next_id = $1 
		WHERE id = $2
		`
		_, err = tx.Exec(ctx, query, sectionID, *prevID)
		if err != nil {
			logger.Error("failed to update previous section's next_id", err, "method", "CreateMenuSection", "prevID", prevID)
			return nil, fmt.Errorf("failed to update previous section's next_id: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		logger.Error("failed to commit transaction", err, "method", "CreateMenuSection")
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return r.GetMenuSection(ctx, sectionID)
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

func (r *MenuRepo) determinePrevNext(ctx context.Context, tx pgx.Tx, parentID uuid.UUID) (*uuid.UUID, *uuid.UUID, error) {
	var prevID *uuid.UUID
	query := `
	SELECT id FROM menu_sections
	WHERE parent_id = $1
	ORDER BY created_at DESC LIMIT 1
	`
	err := tx.QueryRow(ctx, query, parentID).Scan(&prevID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// нет children блоков
			return nil, nil, nil
		}
		logger.Error("failed to determine prev/next IDs", err, "method", "determinePrevNext", "parentID", parentID)
		return nil, nil, fmt.Errorf("failed to determine prev/next IDs: %w", err)
	}
	return prevID, nil, nil
}

func (r *MenuRepo) GetMenuSection(ctx context.Context, id uuid.UUID) (*models.MenuSection, error) {
	query := `
		SELECT 
			ms.id, ms.parent_id, ms.title, ms.description, ms.text_content, ms.link, ms.created_at, ms.updated_at,
			COALESCE(array_agg(t.name) FILTER (WHERE t.name IS NOT NULL), '{}') AS tags,
			ms.prev_id, ms.next_id
		FROM menu_sections ms
		LEFT JOIN menu_section_tags mst ON ms.id = mst.section_id
		LEFT JOIN tags t ON mst.tag_id = t.id
		WHERE ms.id = $1
		GROUP BY ms.id
	`

	row := r.db.QueryRow(ctx, query, id)

	var section models.MenuSection
	err := row.Scan(
		&section.ID,
		&section.ParentID,
		&section.Title,
		&section.Description,
		&section.TextContent,
		&section.Link,
		&section.CreatedAt,
		&section.UpdatedAt,
		&section.Tags,
		&section.PrevID,
		&section.NextID,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("menu section with id %s not found: %w", id, err)
		}
		logger.Error("failed to get menu section", err, "id", id)
		return nil, fmt.Errorf("failed to get menu section: %w", err)
	}

	return &section, nil
}
