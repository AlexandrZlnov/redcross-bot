package repository

import (
	"context"
	"fmt"
	"rrc-bot/internal/logger"
	"rrc-bot/internal/menu/models"

	"github.com/google/uuid"
)

// Извлекает раздел меню и его дочерние блоки
func (r *MenuRepo) GetMenuSectionWithChildren(ctx context.Context, id uuid.UUID) (*models.MenuSectionWithChildren, error) {
	section, err := r.GetMenuSection(ctx, id)
	if err != nil {
		logger.Error("Failed to get menu section", err, "id", id)
		return nil, fmt.Errorf("failed to get menu section: %w", err)
	}

	children, err := r.getMenuSectionChildren(ctx, id)
	if err != nil {
		logger.Error("Failed to get menu section children", err, "id", id)
		return nil, fmt.Errorf("failed to get menu section children: %w", err)
	}

	return &models.MenuSectionWithChildren{
		MenuSection: section,
		Children:    children,
	}, nil
}

func (r *MenuRepo) getMenuSectionChildren(ctx context.Context, parentID uuid.UUID) ([]*models.MenuSection, error) {
	query := `
	SELECT
		ms.id, ms.parent_id, ms.title, ms.description, ms.text_content, ms.link, ms.created_at, ms.updated_at,
    	array_agg(t.name) AS tags,
    	ms.prev_id, ms.next_id
	FROM menu_sections ms
	LEFT JOIN menu_section_tags mst ON ms.id = mst.section_id
	LEFT JOIN tags t ON mst.tag_id = t.id
	WHERE ms.parent_id = $1
	GROUP BY ms.id
	ORDER BY ms.created_at
	`

	rows, err := r.db.Query(ctx, query, parentID)
	if err != nil {
		logger.Error("failed to query menu section children", err, "parentID", parentID)
		return nil, fmt.Errorf("failed to query menu section children: %w", err)
	}

	defer rows.Close()

	var children []*models.MenuSection

	for rows.Next() {
		var section models.MenuSection
		err := rows.Scan(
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
			logger.Error("failed to scan menu section children", err, "parentID", parentID)
			return nil, fmt.Errorf("failed to scan menu section children: %w", err)
		}
		children = append(children, &section)
	}

	if err := rows.Err(); err != nil {
		logger.Error("error during rows iteration", err, "parentID", parentID)
		return nil, fmt.Errorf("error during rows iteration: %w", err)
	}

	return children, nil

}
