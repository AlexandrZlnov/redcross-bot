package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"rrc-bot/internal/menu/feedback/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	dsn := "postgres://postgres:postgres@localhost:5432/rrc-bot-test?sslmode=disable"
	var err error
	testPool, err = pgxpool.New(context.Background(), dsn)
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
