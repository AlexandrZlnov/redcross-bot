package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"rrc-bot/internal/config"
	"rrc-bot/internal/logger"
	"rrc-bot/internal/security"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

type mockRepository struct {
	users map[string]security.User
}

func (m *mockRepository) GetUser(ctx context.Context, username string) (security.User, error) {
	user, exists := m.users[username]
	if !exists {
		return security.User{}, errors.New("user not found")
	}
	return user, nil
}

func (m *mockRepository) SaveUserRefreshToken(ctx context.Context, user security.User) error {
	m.users[user.Username] = user
	return nil
}

func (m *mockRepository) InvalidateUserTokens(ctx context.Context, username string) error {
	user, exists := m.users[username]
	if !exists {
		return errors.New("user not found")
	}
	user.RefreshToken = ""
	m.users[username] = user
	return nil
}

func TestAuthService(t *testing.T) {
	logger.Init()

	ctx := context.Background()

	cfg := &config.AuthConfig{
		JWTSecret:     "test_secret",
		AccessExpire:  15 * time.Minute,
		RefreshExpire: 7 * 24 * time.Hour,
	}

	repo := &mockRepository{users: make(map[string]security.User)}

	service := NewAuthService(repo, *cfg)

	password := "testpass"
	hashedPass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	repo.users["testuser"] = security.User{
		Username:     "testuser",
		PasswordHash: string(hashedPass),
		RefreshToken: "test_refresh_token",
	}

	t.Run("successful authentication", func(t *testing.T) {
		tokens, err := service.Authenticate(ctx, "testuser", password)
		assert.NoError(t, err)
		assert.NotEmpty(t, tokens.AccessToken)
		assert.NotEmpty(t, tokens.RefreshToken)
	})

	t.Run("invalid password", func(t *testing.T) {
		_, err := service.Authenticate(ctx, "testuser", "wrongpass")
		assert.Error(t, err)
	})

	t.Run("successful refresh", func(t *testing.T) {
		tokens, _ := service.Authenticate(ctx, "testuser", password)
		if !assert.NoError(t, err) {
			return
		}

		newTokens, err := service.RefreshAccessToken(ctx, "testuser", tokens.RefreshToken)
		assert.NoError(t, err)
		assert.NotEmpty(t, newTokens.AccessToken)
		assert.NotEmpty(t, newTokens.RefreshToken)
	})

	t.Run("successful logout", func(t *testing.T) {
		repo.users["logoutuser"] = security.User{
			Username:     "logoutuser",
			PasswordHash: string(hashedPass),
			RefreshToken: "logout_refresh_token",
		}

		err := service.Logout(context.Background(), "logoutuser", "logout_refresh_token")
		assert.NoError(t, err)
		assert.Equal(t, "", repo.users["logoutuser"].RefreshToken)
	})

	t.Run("logout with invalid refresh token", func(t *testing.T) {
		repo.users["logoutuser2"] = security.User{
			Username:     "logoutuser2",
			PasswordHash: string(hashedPass),
			RefreshToken: "real_token",
		}

		err := service.Logout(context.Background(), "logoutuser2", "fake_token")
		assert.Error(t, err)
		assert.Equal(t, "real_token", repo.users["logoutuser2"].RefreshToken)
	})

}
