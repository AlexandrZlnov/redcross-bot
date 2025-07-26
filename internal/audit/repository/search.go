package repository

import (
	"context"
	"database/sql"
	"fmt"

	"rrc-bot/internal/audit/domain"
	"rrc-bot/internal/logger"

	pg "github.com/lib/pq"
)

// SQL Queries
const (
	searchMenuQuery = `
    WITH RelevantSectionIDs AS (
        SELECT DISTINCT
            mst.section_id
        FROM
            menu_section_tags mst
        JOIN
            tags t ON mst.tag_id = t.id
		JOIN
            menu_sections ms ON mst.section_id = ms.id
        WHERE
            t.name ILIKE $1 AND
			ms.is_searchable = true
)
    SELECT
        ms.id,
        ms.title,
        ms.description,
        ms.link,
        COALESCE(ARRAY_AGG(t_all.name), '{}'::TEXT[]) AS tags
    FROM
        menu_sections ms
    JOIN
        RelevantSectionIDs rsi ON ms.id = rsi.section_id
    LEFT JOIN
        menu_section_tags mst_all ON ms.id = mst_all.section_id
    LEFT JOIN
        tags t_all ON mst_all.tag_id = t_all.id
    GROUP BY
        ms.id, ms.title, ms.description, ms.link
    ORDER BY
        ms.created_at DESC;
`
)

type PostgresSearchRepository struct {
	db *sql.DB
}

func NewPostgresSearchRepository(db *sql.DB) *PostgresSearchRepository {
	return &PostgresSearchRepository{db: db}
}

func (r *PostgresSearchRepository) Search(ctx context.Context, tag string) ([]*domain.MenuItem, error) {

	rows, err := r.db.QueryContext(ctx, searchMenuQuery, tag)
	if err != nil {
		logger.Error("Error executing search query", err, "Tag", tag)
		return nil, fmt.Errorf("failed to search menu sections: %w", err)
	}
	defer rows.Close()

	var menuItems []*domain.MenuItem
	for rows.Next() {
		var itemID string
		var title sql.NullString
		var description sql.NullString
		var link sql.NullString
		var pgTags pg.StringArray

		if err := rows.Scan(&itemID, &title, &description, &link, &pgTags); err != nil {
			logger.Error("Error scanning search result row", err)

			continue
		}

		var menuItemTags []string
		if pgTags != nil && len(pgTags) > 0 {
			for _, tagName := range pgTags {
				if tagName != "" {
					menuItemTags = append(menuItemTags, tagName)
				}
			}
		} else {
			menuItemTags = []string{}
		}

		menuItems = append(menuItems, &domain.MenuItem{
			ID:          itemID,
			Title:       title.String,
			Description: description.String,
			Link:        link.String,
			Tags:        menuItemTags,
		})
	}

	if err = rows.Err(); err != nil {
		logger.Error("Error during rows iteration for search: %v", err)
		return nil, fmt.Errorf("error iterating search results: %w", err)
	}

	return menuItems, nil
}

// Заглушка для тестирования
func (s *PostgresSearchRepository) GetTopQueries(ctx context.Context) (any, error) {
	return nil, nil
}

// Заглушка для тестирования
func (s *PostgresSearchRepository) GetWorstQueries(ctx context.Context) (any, error) {
	return nil, nil
}
