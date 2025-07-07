package repository

import (
	"context"
	"database/sql"
	"rrc-bot/internal/security"
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

type Repository interface {
	GetUser(ctx context.Context, username string) (security.User, error)
	SaveUserRefreshToken(ctx context.Context, user security.User) error
	InvalidateUserTokens(ctx context.Context, username string) error
}
