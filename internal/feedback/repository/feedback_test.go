package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"rrc-bot/internal/feedback/models"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	//св"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

var testPool *sql.DB

func TestMain(m *testing.M) {
	// dsn := "postgres://postgres:postgres@localhost:5432/public?sslmode=disable"
	// Загружаем .env.local из корня проекта
	_ = godotenv.Load("../../../.env.local")

	host := os.Getenv("POSTGRES_HOST")
	if host == "" {
		host = "localhost"
	}

	port := os.Getenv("POSTGRES_PORT")
	if port == "" {
		port = "5432"
	}

	user := os.Getenv("POSTGRES_USERNAME")
	password := os.Getenv("POSTGRES_PASSWORD")
	dbname := os.Getenv("POSTGRES_DBNAME")

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		user, password, host, port, dbname,
	)
	fmt.Println("---- dsn: ", dsn)
	var err error
	testPool, err = sql.Open("postgres", dsn)
	if err != nil {
		panic(err)
	}

	defer testPool.Close()
	os.Exit(m.Run())
}

func TestCreateFeedback(t *testing.T) {
	repo := NewFeedbackRepo(testPool)

	testCases := []struct {
		feedbackType string
	}{
		{feedbackType: "problem"},
		{feedbackType: "review"},
		{feedbackType: "question"},
	}

	for _, tc := range testCases {
		params := models.FeedbackCreateParams{
			Username: "testuser",
			Message:  "Test feedback message",
			Type:     models.FeedbackType(tc.feedbackType),
		}

		ctx := context.Background()
		feedback, err := repo.CreateFeedback(ctx, params)
		require.NoError(t, err, "type: %s", tc.feedbackType)
		require.NotNil(t, feedback)

		_, err = uuid.Parse(feedback.ID)
		require.NoError(t, err)
		require.Equal(t, params.Username, feedback.Username)
		require.Equal(t, params.Message, feedback.Message)
		require.Equal(t, params.Type, feedback.Type)
		require.WithinDuration(t, time.Now(), feedback.CreatedAt, time.Second)
	}
}
