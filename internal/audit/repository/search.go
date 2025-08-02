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
	logSearchQuery = `
		INSERT INTO audit_logs (user_id, action, query_text, result_count)
		VALUES ($1, $2, $3, $4)
	`

	getTopQueriesQuery = `
		SELECT 
			query_text,
			COUNT(*) as count,
			AVG(result_count) as avg_results,
			MAX(created_at) as last_used
		FROM audit_logs 
		WHERE action = 'search' AND query_text IS NOT NULL
		GROUP BY query_text 
		ORDER BY count DESC, avg_results DESC
		LIMIT 10
	`

	getWorstQueriesQuery = `
		SELECT 
			query_text,
			COUNT(*) as count,
			AVG(result_count) as avg_results,
			MAX(created_at) as last_used
		FROM audit_logs 
		WHERE action = 'search' AND query_text IS NOT NULL
		GROUP BY query_text 
		ORDER BY avg_results ASC, count DESC
		LIMIT 10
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

func (r *PostgresSearchRepository) LogSearch(ctx context.Context, userID *string, queryText string, resultCount int) error {
	_, err := r.db.ExecContext(ctx, logSearchQuery, userID, "search", queryText, resultCount)
	if err != nil {
		logger.Error("Error logging search query", err, "Query", queryText, "UserID", userID)
		return fmt.Errorf("failed to log search query: %w", err)
	}
	return nil
}

func (r *PostgresSearchRepository) GetTopQueries(ctx context.Context) ([]*domain.QueryStats, error) {
	rows, err := r.db.QueryContext(ctx, getTopQueriesQuery)
	if err != nil {
		logger.Error("Error executing get top queries", err)
		return nil, fmt.Errorf("failed to get top queries: %w", err)
	}
	defer rows.Close()

	var stats []*domain.QueryStats
	for rows.Next() {
		var queryText string
		var count int
		var avgResults sql.NullFloat64
		var lastUsed sql.NullString

		if err := rows.Scan(&queryText, &count, &avgResults, &lastUsed); err != nil {
			logger.Error("Error scanning top queries result row", err)
			continue
		}

		stats = append(stats, &domain.QueryStats{
			QueryText:  queryText,
			Count:      count,
			AvgResults: avgResults.Float64,
			LastUsed:   lastUsed.String,
		})
	}

	if err = rows.Err(); err != nil {
		logger.Error("Error during rows iteration for top queries: %v", err)
		return nil, fmt.Errorf("error iterating top queries results: %w", err)
	}

	return stats, nil
}

func (r *PostgresSearchRepository) GetWorstQueries(ctx context.Context) ([]*domain.QueryStats, error) {
	rows, err := r.db.QueryContext(ctx, getWorstQueriesQuery)
	if err != nil {
		logger.Error("Error executing get worst queries", err)
		return nil, fmt.Errorf("failed to get worst queries: %w", err)
	}
	defer rows.Close()

	var stats []*domain.QueryStats
	for rows.Next() {
		var queryText string
		var count int
		var avgResults sql.NullFloat64
		var lastUsed sql.NullString

		if err := rows.Scan(&queryText, &count, &avgResults, &lastUsed); err != nil {
			logger.Error("Error scanning worst queries result row", err)
			continue
		}

		stats = append(stats, &domain.QueryStats{
			QueryText:  queryText,
			Count:      count,
			AvgResults: avgResults.Float64,
			LastUsed:   lastUsed.String,
		})
	}

	if err = rows.Err(); err != nil {
		logger.Error("Error during rows iteration for worst queries: %v", err)
		return nil, fmt.Errorf("error iterating worst queries results: %w", err)
	}
	return stats, nil
}
