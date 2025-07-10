package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"rrc-bot/internal/menu/models"
	"rrc-bot/internal/menu/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testConnStr = "postgres://postgres:postgres@localhost:5432/rrc-bot-test?sslmode=disable"

func createTestRepo(t *testing.T) (*repository.MenuRepo, *pgxpool.Pool) {
	pool, err := pgxpool.New(context.Background(), testConnStr)
	require.NoError(t, err, "Failed to connect to test database")

	err = pool.Ping(context.Background())
	require.NoError(t, err, "Failed to ping database")

	repo := repository.NewMenuRepo(pool)
	return repo, pool
}

func cleanupDB(t *testing.T, pool *pgxpool.Pool) {
	_, err := pool.Exec(context.Background(), `
		TRUNCATE TABLE menu_sections CASCADE;
		TRUNCATE TABLE tags RESTART IDENTITY CASCADE;
	`)
	require.NoError(t, err, "Failed to clean up database")
}

func TestMain(m *testing.M) {
	pool, err := pgxpool.New(context.Background(), testConnStr)
	if err != nil {
		panic("Failed to connect to test database: " + err.Error())
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		panic("Failed to ping database: " + err.Error())
	}

	code := m.Run()
	os.Exit(code)
}

func TestCreateMenuSection(t *testing.T) {
	repo, pool := createTestRepo(t)
	defer pool.Close()
	defer cleanupDB(t, pool)

	t.Run("Simple section creation", func(t *testing.T) {
		params := models.MenuSectionCreateParams{
			Title: "Main Menu",
		}

		section, err := repo.CreateMenuSection(context.Background(), params)
		require.NoError(t, err)

		assert.NotEqual(t, uuid.Nil, section.ID)
		assert.Equal(t, "Main Menu", section.Title)
		assert.WithinDuration(t, time.Now(), section.CreatedAt, 2*time.Second)
	})

	t.Run("Section with tags", func(t *testing.T) {
		params := models.MenuSectionCreateParams{
			Title: "Help Section",
			Tags:  []string{"info", "support"},
		}

		section, err := repo.CreateMenuSection(context.Background(), params)
		require.NoError(t, err)

		assert.Len(t, section.Tags, 2)
		assert.ElementsMatch(t, []string{"info", "support"}, section.Tags)

		var tagCount int
		err = pool.QueryRow(context.Background(),
			"SELECT COUNT(*) FROM tags WHERE name = ANY($1)",
			[]string{"info", "support"}).Scan(&tagCount)
		require.NoError(t, err)
		assert.Equal(t, 2, tagCount)
	})

	t.Run("Section with parent", func(t *testing.T) {
		parent, err := repo.CreateMenuSection(context.Background(), models.MenuSectionCreateParams{
			Title: "Parent Section",
		})
		require.NoError(t, err)

		child, err := repo.CreateMenuSection(context.Background(), models.MenuSectionCreateParams{
			Title:    "Child Section",
			ParentID: &parent.ID,
		})
		require.NoError(t, err)

		assert.Equal(t, parent.ID, *child.ParentID)

		var parentID uuid.UUID
		err = pool.QueryRow(context.Background(),
			"SELECT parent_id FROM menu_sections WHERE id = $1",
			child.ID).Scan(&parentID)
		require.NoError(t, err)
		assert.Equal(t, parent.ID, parentID)
	})

	t.Run("Section with content", func(t *testing.T) {
		inputJSON := []byte(`{"email":"contact@example.com"}`)
		params := models.MenuSectionCreateParams{
			Title:       "Contacts",
			Description: "Contact information",
			TextContent: inputJSON,
			Link:        "https://example.com/contacts",
		}

		section, err := repo.CreateMenuSection(context.Background(), params)
		require.NoError(t, err)

		assert.Equal(t, "Contact information", section.Description)
		assert.JSONEq(t, string(inputJSON), string(section.TextContent))
		assert.Equal(t, "https://example.com/contacts", section.Link)

		var (
			dbDescription string
			dbContent     []byte
			dbLink        string
		)
		err = pool.QueryRow(context.Background(),
			"SELECT description, text_content, link FROM menu_sections WHERE id = $1",
			section.ID).Scan(&dbDescription, &dbContent, &dbLink)
		require.NoError(t, err)

		assert.Equal(t, params.Description, dbDescription)
		assert.Equal(t, params.Link, dbLink)
		assert.JSONEq(t, string(inputJSON), string(dbContent))
	})
	t.Run("Invalid parent ID", func(t *testing.T) {
		invalidID := uuid.New()
		params := models.MenuSectionCreateParams{
			Title:    "Invalid Parent",
			ParentID: &invalidID,
		}

		_, err := repo.CreateMenuSection(context.Background(), params)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to insert menu section")
	})
}
