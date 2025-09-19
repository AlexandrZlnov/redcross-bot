package usecase

import (
	"rrc-bot/internal/config"
	"rrc-bot/internal/logger"
	"rrc-bot/internal/security/usecase/repository"
)

type AuthService struct {
	repo   repository.Repository
	config config.AuthConfig
}

func NewAuthService(repo repository.Repository, cfg config.AuthConfig) *AuthService {
	logger.Info("Creating new AuthService")

	return &AuthService{
		repo:   repo,
		config: cfg,
	}
}
