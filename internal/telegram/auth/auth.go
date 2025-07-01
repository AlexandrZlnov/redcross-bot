package auth

import (
	"context"
	"errors"
	"time"

	"rrc-bot/internal/logger"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type AuthService struct {
	repo   Repository
	config *JWTConfig
	//logger *logger.Logger
}

type JWTConfig struct {
	JWTSecret     string
	AccessExpire  time.Duration
	RefreshExpire time.Duration
}

type Repository interface {
	GetUser(username string) (User, error)
	SaveUserRefreshToken(user User) error
	InvalidateUserTokens(ctx context.Context, username string) error
}

type User struct {
	Username     string
	PasswordHash string
	RefreshToken string
}

func NewAuthService(repo Repository, cfg *JWTConfig) *AuthService {
	logger.Info("Creating new AuthService")
	return &AuthService{
		repo:   repo,
		config: cfg,
		//logger: logger.L(),
	}
}

// Authenticate выполняет аутентификацию пользователя и генерирует пару JWT-токенов
// Предназначен для использования обработчике эндпоинта /auth
func (s *AuthService) Authenticate(username, password string) (*TokenPair, error) {
	user, err := s.repo.GetUser(username)
	if err != nil {
		logger.Error("Failed to get user", err, "username", username)
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		logger.Error("Invalid user password", err, "username", username)
		return nil, errors.New("invalid credentials")
	}

	tokens, err := s.generateNewTokensPair(username)
	if err != nil {
		logger.Error("Failed to generate tokens", err, "username", username)
		return nil, errors.New("failed to generate tokens")
	}

	logger.Info("User successfully authenticated", "username", username)
	return tokens, nil
}

// RefreshToken обновляет пару JWT-токенов (access + refresh) для пользователя
// Предназначен для использования обработчике эндпоинта /refresh
func (s *AuthService) RefreshToken(username string, refreshToken string) (*TokenPair, error) {
	logger.Debug("Refreshing tokens", "username", username)

	user, err := s.repo.GetUser(username)
	if err != nil {
		logger.Error("User not found for refresh token", err, "username", username)
		return nil, errors.New("user not found")
	}

	if user.RefreshToken != refreshToken {
		logger.Warn("Invalid refresh token", "username", username)
		return nil, errors.New("invalid refresh token")
	}

	tokens, err := s.generateNewTokensPair(username)
	if err != nil {
		logger.Error("Failed to generate new tokens when called from RefreshToken method", err,
			"username", username)
		return nil, errors.New("failed to generate tokens")
	}

	logger.Info("Tokens refreshed successfully", "username", username)
	return tokens, nil

}

func (s *AuthService) generateNewTokensPair(username string) (*TokenPair, error) {
	user, err := s.repo.GetUser(username)
	if err != nil {
		logger.Error("User not found for generate new tokens pair", err, "username", username)
		return nil, errors.New("user not found")
	}

	accessToken, err := s.generateToken(username, s.config.AccessExpire)
	if err != nil {
		logger.Error("Failed to generate access token", err, "username", username)
		return nil, err
	}

	refreshToken, err := s.generateToken(username, s.config.RefreshExpire)
	if err != nil {
		logger.Error("Failed to generate refresh token", err, "username", username)
		return nil, err
	}

	user.RefreshToken = refreshToken

	if err := s.repo.SaveUserRefreshToken(user); err != nil {
		logger.Error("Failed to save user thith new refresh token", err, "username", username)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthService) generateToken(username string, experation time.Duration) (string, error) {
	claims := &Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(experation)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   username,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWTSecret))
}

// Logout invalidates the user's refresh token
func (s *AuthService) Logout(ctx context.Context, username, refreshToken string) error {
	logger.Debug("Logging out user", "username", username)
	user, err := s.repo.GetUser(username)
	if err != nil {
		logger.Error("User not found for logout", err, "username", username)
		return errors.New("user not found")
	}
	if user.RefreshToken != refreshToken {
		logger.Warn("Invalid refresh token for logout", "username", username)
		return errors.New("invalid refresh token")
	}
	if err := s.repo.InvalidateUserTokens(ctx, username); err != nil {
		logger.Error("Failed to invalidate tokens in repo", err, "username", username)
		return errors.New("failed to invalidate tokens")
	}
	logger.Info("User logged out successfully", "username", username)
	return nil
}
