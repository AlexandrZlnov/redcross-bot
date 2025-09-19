// тест работает при запущеной базе данных
// очитка таблиц после каждого теста оключена в 72й строке

package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"database/sql"

	"testing"

	"github.com/google/uuid"
	_ "github.com/lib/pq"

	"rrc-bot/internal/config"
	"rrc-bot/internal/logger"
	"rrc-bot/internal/menu/models"
)

const getMenuBlockByIDQuery = `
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
    WHERE ms.id = $1
    GROUP BY ms.id, ms.parent_id, ms.title, ms.description, ms.content, ms.is_searchable, ms.created_at, ms.updated_at
`

// integration/menu_block_test.go
func TestUpdateMenuBlockIntegration(t *testing.T) {
	// 1. Загрузка конфигурации (замените на ваш способ загрузки)
	cfg := &config.Config{
		Postgres: config.PostgresConfig{
			Host:     "localhost",
			Port:     5432,
			User:     "postgres",
			Password: "postgres",
			DBName:   "postgres",
		},
	}

	// 2. Инициализация подключения к базе данных
	db, err := InitPg(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Failed to initialize database connection: %v", err)
	}
	defer db.Close()

	// Проверяем, что подключение работает
	err = db.Ping()
	if err != nil {
		t.Fatalf("Failed to ping database: %v", err)
	}
	logger.Info("Пинг прошел")

	// 3. Создание экземпляра репозитория
	repo := NewPostgresMenuBlockRepository(db)

	// Добавить очистку Базы Данных при необходимости
	//defer cleanDB(db)

	ctx := context.Background()

	Title := "title_test2"
	Description := "description_test2"
	Content := "content_test2"
	Link := "link_test2"
	IsSearchable := false
	Tags := []string{"Test2"}

	// Создаем тестовые данные
	block := &models.MenuBlock{
		Title:        &Title,
		Description:  &Description,
		Content:      &Content,
		Link:         &Link,
		IsSearchable: IsSearchable,
		Tags:         Tags,
	}

	// Cоздаем блок
	createdBlock, err := repo.Create(ctx, block)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Получаем ID созданного блока
	// Выводим на консоль созданный блок
	newBlockID := createdBlock.ID
	newBlock, _ := repo.GetByID(ctx, newBlockID)
	newBlockJSON, _ := json.MarshalIndent(newBlock, "", "  ")
	fmt.Println("\nID нового блока:", newBlockID, "\nНовый блок:", string(newBlockJSON))

	// Проверяем работу UpdateSearchVisibility
	err = repo.UpdateSearchVisibility(ctx, newBlockID, true)
	if err != nil {
		t.Fatalf("UpdateSearchVisibility failed: %v", err)
	}

	changedSearchVisibilityBlock, _ := repo.GetByID(ctx, newBlockID)
	// changedSearchVisibilityBlockJSON, _ := json.MarshalIndent(changedSearchVisibilityBlock, "", "  ")
	// fmt.Println("\nID блока с измененной видимости:", newBlockID, "\nБлок с измененной видимости:", string(changedSearchVisibilityBlockJSON))

	// Проверяем результат UpdateSearchVisibility
	if changedSearchVisibilityBlock.IsSearchable != true {
		t.Errorf("Expected IsSearchable 'true', got '%t'", changedSearchVisibilityBlock.IsSearchable)
	}

	// Обновляем блок для проверки Update

	updatedTitle := "updated_title_test2"
	updateData := *changedSearchVisibilityBlock
	updateData.Title = &updatedTitle

	updatedBlock, err := repo.Update(ctx, &updateData)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	updatedBlockID := updatedBlock.ID
	updatedBlockDB, _ := repo.GetByID(ctx, updatedBlockID)
	updatedBlockJSON, _ := json.MarshalIndent(updatedBlockDB, "", "  ")
	fmt.Println("\nID обновленного блока:", updatedBlockID, "\nОбновленный блок:", string(updatedBlockJSON))

	// Проверяем результат Update
	if updatedBlock.Title != &updatedTitle {
		t.Errorf("Expected title 'updated_title_test2', got '%s'", *updatedBlock.Title)
	}

	// // Проверяем, что изменения сохранились в БД
	fetchedBlock, err := repo.GetByID(ctx, updatedBlock.ID)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if fetchedBlock == nil || *fetchedBlock.Title != updatedTitle {
		t.Error("Update was not persisted in database")
	}
}

func (r *PostgresMenuBlockRepository) GetByID(ctx context.Context, ID uuid.UUID) (*models.MenuBlock, error) {
	row := r.db.QueryRowContext(ctx, getMenuBlockByIDQuery, ID)

	var b models.MenuBlock
	err := row.Scan(&b.ID, &b.ParentID, &b.Title, &b.Description,
		&b.Content, &b.IsSearchable, &b.CreatedAt, &b.UpdatedAt, &b.Tags)
	if err != nil {
		return nil, err
	}

	return &b, nil
}

func cleanDB(db *sql.DB) {
	db.Exec("DELETE FROM menu_section_tags")
	db.Exec("DELETE FROM tags")
	db.Exec("DELETE FROM menu_sections")
}
