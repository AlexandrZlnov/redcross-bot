//go:build integration

package migrations_test

import (
	"context"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"testing"
	"time"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	ctx := context.Background()

	pgContainer, err := postgres.Run(
		ctx,
		"postgres:15-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)

	connStr, err := pgContainer.ConnectionString(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)

	err = goose.SetDialect("postgres")
	require.NoError(t, err)

	return pool
}

func TestMenuSectionOperations(t *testing.T) {
	ctx := context.Background()
	pool := setupTestDB(t)
	defer pool.Close()

	// Apply migrations
	err := goose.Up(stdlib.OpenDBFromPool(pool), "./")
	require.NoError(t, err)

	t.Run("CreateMenuSectionWithTags", func(t *testing.T) {
		var sectionID pgtype.UUID
		err := pool.QueryRow(ctx, `
			INSERT INTO menu_sections (title, description)
			VALUES ('About', 'All info about company')
			RETURNING id
		`).Scan(&sectionID)
		require.NoError(t, err)

		var tagIDs []int
		for _, tagName := range []string{"donor", "buh", "teamlead"} {
			var tagID int
			err := pool.QueryRow(ctx, `
				INSERT INTO tags (name)
				VALUES ($1)
				ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
				RETURNING id
			`, tagName).Scan(&tagID)
			require.NoError(t, err)
			tagIDs = append(tagIDs, tagID)
		}

		for _, tagID := range tagIDs {
			_, err = pool.Exec(ctx, `
				INSERT INTO menu_section_tags (section_id, tag_id)
				VALUES ($1, $2)
			`, sectionID, tagID)
			require.NoError(t, err)
		}

		var tagCount int
		err = pool.QueryRow(ctx, `
			SELECT COUNT(*) FROM menu_section_tags
			WHERE section_id = $1
		`, sectionID).Scan(&tagCount)
		require.NoError(t, err)
		require.Equal(t, 3, tagCount)
	})

	t.Run("TreeSections", func(t *testing.T) {

		var parentID pgtype.UUID
		err := pool.QueryRow(ctx, `
			INSERT INTO menu_sections (title)
			VALUES ('Parent Section')
			RETURNING id
		`).Scan(&parentID)
		require.NoError(t, err)

		var childID pgtype.UUID
		err = pool.QueryRow(ctx, `
			INSERT INTO menu_sections (title, parent_id)
			VALUES ('Child Section', $1)
			RETURNING id
		`, parentID).Scan(&childID)
		require.NoError(t, err)

		var actualParentID pgtype.UUID
		err = pool.QueryRow(ctx, `
			SELECT parent_id FROM menu_sections
			WHERE id = $1
		`, childID).Scan(&actualParentID)
		require.NoError(t, err)
		require.Equal(t, parentID, actualParentID)
	})
	t.Run("TestCascadeDelete", func(t *testing.T) {
		var sectionID pgtype.UUID
		err := pool.QueryRow(ctx, `
        INSERT INTO menu_sections (title) 
        VALUES ('Section to delete')
        RETURNING id
    `).Scan(&sectionID)
		require.NoError(t, err)

		var tagID int
		err = pool.QueryRow(ctx, `
        INSERT INTO tags (name) 
        VALUES ('test-tag')
        RETURNING id
    `).Scan(&tagID)
		require.NoError(t, err)

		_, err = pool.Exec(ctx, `
        INSERT INTO menu_section_tags (section_id, tag_id)
        VALUES ($1, $2)
    `, sectionID, tagID)
		require.NoError(t, err)

		_, err = pool.Exec(ctx, `DELETE FROM menu_sections WHERE id = $1`, sectionID)
		require.NoError(t, err)

		var count int
		err = pool.QueryRow(ctx, `
        SELECT COUNT(*) FROM menu_section_tags 
        WHERE section_id = $1
    `, sectionID).Scan(&count)
		require.NoError(t, err)
		require.Equal(t, 0, count, "The link should have been removed in cascade.")

		err = pool.QueryRow(ctx, `SELECT 1 FROM tags WHERE id = $1`, tagID).Scan(&count)
		require.NoError(t, err)
		require.Equal(t, 1, count, "The tag shouldn't have been removed.")
	})

}
