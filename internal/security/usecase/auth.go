package usecase

import (
	"context"
	"errors"
	"time"

	"rrc-bot/internal/logger"
	"rrc-bot/internal/security"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Authenticate выполняет аутентификацию пользователя и генерирует пару JWT-токенов
func (s *AuthService) Authenticate(ctx context.Context, username, password string) (*security.TokenPair, error) {
	user, err := s.repo.GetUser(ctx, username)
	if err != nil {
		logger.Error("Failed to get user", err, "username", username)
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		logger.Error("Invalid user password", err, "username", username)
		return nil, errors.New("invalid credentials")
	}

	tokens, err := s.generateNewTokensPair(ctx, username)
	if err != nil {
		logger.Error("Failed to generate tokens", err, "username", username)
		return nil, errors.New("failed to generate tokens")
	}

	logger.Info("User successfully authenticated", "username", username)

	return tokens, nil
}

// RefreshToken обновляет Access токен для пользователя
func (s *AuthService) RefreshAccessToken(ctx context.Context, username string, refreshToken string) (*security.TokenPair, error) {
	logger.Debug("Refreshing tokens", "username", username)

	user, err := s.repo.GetUser(ctx, username)
	if err != nil {
		logger.Error("User not found for refresh token", err, "username", username)
		return nil, errors.New("user not found")
	}

	if user.RefreshToken != refreshToken {
		logger.Warn("Invalid refresh token", "username", username)
		return nil, errors.New("invalid refresh token")
	}

	tokens, err := s.generateAccessWithOldRefresh(ctx, username, refreshToken)
	if err != nil {
		logger.Error("Failed to generate new tokens when called from RefreshToken method", err,
			"username", username)
		return nil, errors.New("failed to generate tokens")
	}

	logger.Info("AccessToken refreshed successfully", "username", username)

	return tokens, nil
}

func (s *AuthService) generateNewTokensPair(ctx context.Context, username string) (*security.TokenPair, error) {
	user, err := s.repo.GetUser(ctx, username)
	if err != nil {
		logger.Error("User not found for generate new tokens pair", err, "username", username)
		return nil, errors.New("user not found")
	}

	accessToken, err := s.generateToken(&user, s.config.AccessExpire)
	if err != nil {
		logger.Error("Failed to generate access token", err, "username", username)
		return nil, err
	}

	refreshToken, err := s.generateToken(&user, s.config.RefreshExpire)
	if err != nil {
		logger.Error("Failed to generate refresh token", err, "username", username)
		return nil, err
	}

	user.RefreshToken = refreshToken

	if err := s.repo.SaveUserRefreshToken(ctx, user); err != nil {
		logger.Error("Failed to save user thith new refresh token", err, "username", username)
	}

	return &security.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthService) generateToken(user *security.User, duration time.Duration) (string, error) {
	tNow := time.Now()

	claims := &security.Claims{
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(tNow.Add(duration)),
			IssuedAt:  jwt.NewNumericDate(tNow),
			Subject:   user.Username,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(s.config.JWTSecret))
}

// Logout invalidates the user's refresh token
func (s *AuthService) Logout(ctx context.Context, username, refreshToken string) error {
	logger.Debug("Logging out user", "username", username)

	user, err := s.repo.GetUser(ctx, username)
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

func ParseToken(refrestTokenStr, secret string) (*security.Claims, error) {
	token, err := jwt.ParseWithClaims(refrestTokenStr, &security.Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*security.Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrTokenInvalidClaims
}

func (s *AuthService) generateAccessWithOldRefresh(ctx context.Context, username, refreshToken string) (*security.TokenPair, error) {
	user, err := s.repo.GetUser(ctx, username)

	if err != nil {
		return nil, errors.New("user not found")
	}

	accessToken, err := s.generateToken(&user, s.config.AccessExpire)
	if err != nil {
		return nil, err
	}

	return &security.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken, // возвращаем старый
	}, nil
}
