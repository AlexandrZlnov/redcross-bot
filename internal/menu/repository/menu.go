package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"rrc-bot/internal/logger"
	"rrc-bot/internal/menu/models"
	"strings"

	"github.com/google/uuid"
)

// SQL Queries
const (
	getAllMenuBlocksQuery = `
    SELECT 
        ms.id, 
        ms.parent_id, 
        ms.title, 
        ms.description,
        ms.content, 
        ms.is_searchable, 
        ms.created_at, 
        ms.updated_at,
        ARRAY_AGG(t.name) FILTER (WHERE t.name IS NOT NULL) as tags
    FROM menu_sections ms
    LEFT JOIN menu_section_tags mst ON ms.id = mst.section_id
    LEFT JOIN tags t ON mst.tag_id = t.id
    GROUP BY ms.id, ms.parent_id, ms.title, ms.description, ms.content, ms.is_searchable, ms.created_at, ms.updated_at
    ORDER BY ms.created_at DESC
`

	getAllMenuBlocksQueryByParentID = `
    SELECT 
        ms.id, 
        ms.parent_id, 
        ms.title, 
        ms.description,
        ms.content, 
        ms.is_searchable, 
        ms.created_at, 
        ms.updated_at,
        ARRAY_AGG(t.name) FILTER (WHERE t.name IS NOT NULL) as tags
    FROM menu_sections ms
    LEFT JOIN menu_section_tags mst ON ms.id = mst.section_id
    LEFT JOIN tags t ON mst.tag_id = t.id
    WHERE ms.parent_id = $1
    GROUP BY ms.id, ms.parent_id, ms.title, ms.description, ms.content, ms.is_searchable, ms.created_at, ms.updated_at
    ORDER BY ms.created_at DESC
`
	getTopLevelMenuBlocksQuery = `
    SELECT 
        ms.id, 
        ms.parent_id, 
        ms.title, 
        ms.description,
        ms.content, 
        ms.is_searchable, 
        ms.created_at, 
        ms.updated_at,
        ARRAY_AGG(t.name) FILTER (WHERE t.name IS NOT NULL) as tags
    FROM menu_sections ms
    LEFT JOIN menu_section_tags mst ON ms.id = mst.section_id
    LEFT JOIN tags t ON mst.tag_id = t.id
    WHERE ms.parent_id IS NULL
    GROUP BY ms.id, ms.parent_id, ms.title, ms.description, ms.content, ms.is_searchable, ms.created_at, ms.updated_at
    ORDER BY ms.created_at ASC
`

	createMenuBlockQuery = `INSERT INTO menu_sections (parent_id, title, description, content, link, is_searchable) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`

	updateMenuBlockQuery = `UPDATE menu_sections SET parent_id=$2, title=$3, description=$4, content=$5, link=$6, is_searchable=$7 WHERE id=$1`

	updateSearchVisibilityQuery = `UPDATE menu_sections SET is_searchable=$2 WHERE id=$1`

	queryMenuBlockСontentByID = `SELECT content FROM menu_sections WHERE id = $1`

	deleteMenuBlockQuery = `DELETE FROM menu_sections WHERE id = $1`

	getOrCreateTagQuery = `INSERT INTO tags (name) VALUES ($1) ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`

	insertSectionTagQuery = `INSERT INTO menu_section_tags (section_id, tag_id) VALUES ($1, $2)`

	deleteTagsBySectionQuery = `DELETE FROM menu_section_tags WHERE section_id = $1`

	queryGetMenuBlocksByID = `
	SELECT 
        ms.id, 
        ms.parent_id, 
        ms.title, 
        ms.description,
        ms.content, 
		ms.link,
        ms.is_searchable, 
        ms.created_at, 
        ms.updated_at,
        ARRAY_AGG(t.name) FILTER (WHERE t.name IS NOT NULL) as tags
    FROM menu_sections ms
    LEFT JOIN menu_section_tags mst ON ms.id = mst.section_id
    LEFT JOIN tags t ON mst.tag_id = t.id
	WHERE ms.id = $1
    GROUP BY ms.id, ms.parent_id, ms.title, ms.description, ms.content, ms.link, ms.is_searchable, ms.created_at, ms.updated_at
    `
)

// GetAll retrieves all menu blocks
func (r *PostgresMenuBlockRepository) GetAll(ctx context.Context) ([]*models.MenuBlock, error) {
	rows, err := r.db.Query(getAllMenuBlocksQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var blocks []*models.MenuBlock
	for rows.Next() {
		var b models.MenuBlock

		if err := rows.Scan(&b.ID, &b.ParentID, &b.Title, &b.Description, &b.Content, &b.IsSearchable, &b.CreatedAt, &b.UpdatedAt, &b.Tags); err != nil {
			return nil, errors.New("failed to scan row")
		}

		blocks = append(blocks, &b)
	}

	return blocks, nil
}

// Create inserts a new menu block into the database and links it with tags
func (r *PostgresMenuBlockRepository) Create(ctx context.Context, block *models.MenuBlock) (*models.MenuBlock, error) {
	err := r.db.QueryRowContext(
		ctx,
		createMenuBlockQuery,
		block.ParentID, block.Title, block.Description, block.Content, block.Link, block.IsSearchable,
	).Scan(&block.ID)

	if err != nil {
		logger.Error("Failed to create menu block", err)

		return nil, err
	}

	for _, tag := range block.Tags {
		if tag == "" {
			continue
		}

		var tagID int
		err := r.db.QueryRowContext(ctx,
			`INSERT INTO tags (name) VALUES ($1) ON CONFLICT (name) DO UPDATE SET name=EXCLUDED.name RETURNING id`,
			tag).Scan(&tagID)
		if err != nil {
			logger.Error("Failed to insert or retrieve tag", err)

			return nil, err
		}

		_, err = r.db.ExecContext(ctx,
			`INSERT INTO menu_section_tags (section_id, tag_id) VALUES ($1, $2)`,
			block.ID, tagID)
		if err != nil {
			logger.Error("Failed to associate tag with menu block", err)

			return nil, err
		}
	}

	return block, nil
}

// Update modifies an existing menu block
func (r *PostgresMenuBlockRepository) Update(ctx context.Context, block *models.MenuBlock) (*models.MenuBlock, error) {
	err := r.executeInTransaction(ctx, func(tx *sql.Tx) error {

		if _, err := tx.ExecContext(ctx, updateMenuBlockQuery,
			block.ID, block.ParentID, block.Title, block.Description, block.Content, block.Link, block.IsSearchable,
		); err != nil {
			logger.Error("Failed to update menu block", err)
			return err
		}

		if block.Tags == nil {
			return nil
		}

		if _, err := tx.ExecContext(ctx, deleteTagsBySectionQuery, block.ID); err != nil {
			logger.Error("Failed to delete existing tags for menu block", err)
			return err
		}

		uniq := make(map[string]struct{}, len(block.Tags))
		for _, raw := range block.Tags {
			name := strings.TrimSpace(raw)
			if name == "" {
				continue
			}
			if _, ok := uniq[name]; ok {
				continue
			}
			uniq[name] = struct{}{}

			var tagID int
			if err := tx.QueryRowContext(ctx, getOrCreateTagQuery, name).Scan(&tagID); err != nil {
				logger.Error("Failed to insert or retrieve tag", err)
				return err
			}

			if _, err := tx.ExecContext(ctx, insertSectionTagQuery, block.ID, tagID); err != nil {
				logger.Error("Failed to associate tag with menu block", err)
				return err
			}
		}

		return nil
	})

	if err != nil {
		logger.Error("Transaction failed while updating menu block", err)
		return nil, err
	}

	return block, nil
}

// UpdateSearchVisibility updates the search visibility of a menu block
func (r *PostgresMenuBlockRepository) UpdateSearchVisibility(ctx context.Context, id uuid.UUID, isSearchable bool) error {
	err := r.executeInTransaction(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, updateSearchVisibilityQuery, id, isSearchable)
		return err
	})
	if err != nil {
		logger.Error("UpdateSearchVisibility transaction failed", err)
		return err
	}
	return nil
}

func (r *PostgresMenuBlockRepository) Get(ctx context.Context, ID uuid.UUID) ([]*models.MenuBlock, error) {
	rows, err := r.db.QueryContext(ctx, getAllMenuBlocksQueryByParentID, ID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var blocks []*models.MenuBlock
	for rows.Next() {
		var b models.MenuBlock

		if err := rows.Scan(&b.ID, &b.ParentID, &b.Title, &b.Description, &b.Content, &b.IsSearchable, &b.CreatedAt, &b.UpdatedAt, &b.Tags); err != nil {
			return nil, errors.New("failed to scan row")
		}

		blocks = append(blocks, &b)
	}

	return blocks, nil
}

func (r *PostgresMenuBlockRepository) GetTopLevel(ctx context.Context) ([]*models.MenuBlock, error) {
	rows, err := r.db.Query(getTopLevelMenuBlocksQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var blocks []*models.MenuBlock
	for rows.Next() {
		var b models.MenuBlock

		if err := rows.Scan(&b.ID, &b.ParentID, &b.Title, &b.Description, &b.Content, &b.IsSearchable, &b.CreatedAt, &b.UpdatedAt, &b.Tags); err != nil {
			return nil, errors.New("failed to scan row")
		}

		blocks = append(blocks, &b)
	}

	return blocks, nil
}

func (r *PostgresMenuBlockRepository) GetBlockContent(ctx context.Context, blockID uuid.UUID) (string, error) {
	var content string
	err := r.db.QueryRowContext(ctx, queryMenuBlockСontentByID, blockID).Scan(&content)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", errors.New("block not found")
		}
		return "", fmt.Errorf("failed to get block content: %w", err)
	}

	return content, nil
}

func (r *PostgresMenuBlockRepository) DeleteMenuBlock(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, deleteMenuBlockQuery, id)

	return err
}

func (r *PostgresMenuBlockRepository) GetBlockByID(ctx context.Context, blockID uuid.UUID) (*models.MenuBlock, error) {
	block := &models.MenuBlock{}
	err := r.db.QueryRowContext(
		ctx,
		queryGetMenuBlocksByID,
		blockID,
	).Scan(
		&block.ID,
		&block.ParentID,
		&block.Title,
		&block.Description,
		&block.Content,
		&block.Link,
		&block.IsSearchable,
		&block.CreatedAt,
		&block.UpdatedAt,
		&block.Tags)

	if err != nil {
		logger.Error("failed to get menu block", err)
		return nil, err
	}

	return block, nil
}
