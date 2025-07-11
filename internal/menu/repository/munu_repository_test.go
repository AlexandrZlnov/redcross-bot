package repository_test

import (
	"context"
	"encoding/json"
	"fmt"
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

	// Блок тестов для проверки метода GetMenuSectionWithChildren
	t.Run("Section_with_prev_next_IDs_basic_sequence", func(t *testing.T) {
		parent, err := repo.CreateMenuSection(context.Background(), models.MenuSectionCreateParams{
			Title: "Parent for Sequence",
		})
		require.NoError(t, err)

		// Первый дочерний блок
		child1, err := repo.CreateMenuSection(context.Background(), models.MenuSectionCreateParams{
			Title:    "Child 1",
			ParentID: &parent.ID,
		})
		require.NoError(t, err)

		assert.Nil(t, child1.PrevID, "Child 1 should have nil PrevID")
		assert.Nil(t, child1.NextID, "Child 1 should have nil NextID")

		// Второй дочерний блок
		child2, err := repo.CreateMenuSection(context.Background(), models.MenuSectionCreateParams{
			Title:    "Child 2",
			ParentID: &parent.ID,
		})
		require.NoError(t, err)

		assert.Equal(t, child1.ID, *child2.PrevID, "Child 2 PrevID should point to Child 1")
		assert.Nil(t, child2.NextID, "Child 2 should have nil NextID")

		// Проверка next_id дочерних блоков
		retrievedChild1, err := repo.GetMenuSection(context.Background(), child1.ID)
		require.NoError(t, err)
		assert.Equal(t, child2.ID, *retrievedChild1.NextID, "Child 1 NextID should point to Child 2")
	})

	t.Run("Section_with_prev_next_IDs_three_items", func(t *testing.T) {
		parent, err := repo.CreateMenuSection(context.Background(), models.MenuSectionCreateParams{
			Title: "Parent for Three",
		})
		require.NoError(t, err)

		child1, err := repo.CreateMenuSection(context.Background(), models.MenuSectionCreateParams{
			Title:    "Child 1",
			ParentID: &parent.ID,
		})
		require.NoError(t, err)

		child2, err := repo.CreateMenuSection(context.Background(), models.MenuSectionCreateParams{
			Title:    "Child 2",
			ParentID: &parent.ID,
		})
		require.NoError(t, err)

		child3, err := repo.CreateMenuSection(context.Background(), models.MenuSectionCreateParams{
			Title:    "Child 3",
			ParentID: &parent.ID,
		})
		require.NoError(t, err)

		assert.Nil(t, child1.PrevID, "Child 1 PrevID должен быть nil")
		assert.Equal(t, child1.ID, *child2.PrevID, "Child 2 PrevID должен указывать на Child 1")
		assert.Equal(t, child2.ID, *child3.PrevID, "Child 3 PrevID должен указывать на Child 2")

		retrievedChild1, err := repo.GetMenuSection(context.Background(), child1.ID)
		require.NoError(t, err)
		assert.Equal(t, child2.ID, *retrievedChild1.NextID, "Child 1 NextID должен указывать на Child 2")

		retrievedChild2, err := repo.GetMenuSection(context.Background(), child2.ID)
		require.NoError(t, err)
		assert.Equal(t, child3.ID, *retrievedChild2.NextID, "Child 2 NextID должен указывать на Child 3")

		assert.Nil(t, child3.NextID, "Child 3 NextID should be nil")
	})

	t.Run("Get_Section_with_Children_and_Tags", func(t *testing.T) {
		// Создание родительского блока
		parentTitle := "Parent for Children with Tags"
		parentTags := []string{"common", "parent_tag1", "parent_tag2"}
		parent, err := repo.CreateMenuSection(context.Background(), models.MenuSectionCreateParams{
			Title: parentTitle,
			Tags:  parentTags,
		})
		require.NoError(t, err)

		// Создание дочерних блоков
		child1Title := "Child 1 with Tags"
		child1Tags := []string{"common", "child1_tag1", "child1_tag2"}
		child1, err := repo.CreateMenuSection(context.Background(), models.MenuSectionCreateParams{
			Title:    child1Title,
			ParentID: &parent.ID,
			Tags:     child1Tags,
		})
		require.NoError(t, err)

		child2Title := "Child 2 with Tags"
		child2Tags := []string{"common", "child2_tag1", "child2_tag2"}
		child2, err := repo.CreateMenuSection(context.Background(), models.MenuSectionCreateParams{
			Title:    child2Title,
			ParentID: &parent.ID,
			Tags:     child2Tags,
		})
		require.NoError(t, err)

		sectionWithChildren, err := repo.GetMenuSectionWithChildren(context.Background(), parent.ID)
		require.NoError(t, err)

		// Печать в консоль собранной структуры в JSON формате через функцию PrettyPrint
		fmt.Printf("GetMenuSectionWithChildren result:\n%s\n", PrettyPrint(sectionWithChildren))

		require.NotNil(t, sectionWithChildren.MenuSection, "MenuSection не должен быть nil")
		assert.Equal(t, parent.ID, sectionWithChildren.MenuSection.ID, "Возвращаемый section ID должен совпсать с parent ID")
		assert.Equal(t, parentTitle, sectionWithChildren.MenuSection.Title, "Родительские Title должны совпасть")

		assert.ElementsMatch(t, parentTags, sectionWithChildren.MenuSection.Tags, "Родительские tags должны совпадать")

		assert.Len(t, sectionWithChildren.Children, 2, "Должен иметь 2 дочерних")

		// Проверка 1го дочернего
		foundChild1 := false
		for _, child := range sectionWithChildren.Children {
			if child.ID == child1.ID {
				foundChild1 = true
				assert.Equal(t, child1Title, child.Title, "Child 1 Title должен совпадать")

				// Проверка tags 1го дочернего
				assert.ElementsMatch(t, child1Tags, child.Tags, "Child 1 tags должен совпадать")
				break
			}
		}
		assert.True(t, foundChild1, "Child 1 отсуствует в sectionWithChildren.Children")

		// Проверка 2го дочернего
		foundChild2 := false
		for _, child := range sectionWithChildren.Children {
			if child.ID == child2.ID {
				foundChild2 = true
				assert.Equal(t, child2Title, child.Title, "Child 2 Title должны совпасть")

				// Проверка tags 1го дочернего
				assert.ElementsMatch(t, child2Tags, child.Tags, "Child 2 tags должны совпасть")
				break
			}
		}
		assert.True(t, foundChild2, "Child 2 отсуствует в sectionWithChildren.Children")
	})
}

func PrettyPrint(i interface{}) string {
	s, _ := json.MarshalIndent(i, "", "\t")
	return string(s)
}
