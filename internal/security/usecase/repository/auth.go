package repository

import (
	"context"

	"rrc-bot/internal/logger"
	"rrc-bot/internal/security"
)

const (
	findByUsernameQuery = `
		SELECT username, password_hash, refresh_token 
		FROM users 
		WHERE username = $1
	`

	setTokenQuery = `
		INSERT INTO users (username, password_hash, refresh_token)
		VALUES ($1, $2, $3)
		ON CONFLICT (username) 
		DO UPDATE SET 
			password_hash = EXCLUDED.password_hash,
			refresh_token = EXCLUDED.refresh_token,
			updated_at = NOW()
	`

	invalidateQuery = `
		UPDATE users
		SET refresh_token = '', password_hash = password_hash, updated_at = NOW()
		WHERE username = $1
	`
)

func (r *AuthRepository) GetUser(ctx context.Context, username string) (security.User, error) {
	var user security.User
	err := r.db.QueryRowContext(ctx, findByUsernameQuery, username).Scan(
		&user.Username,
		&user.PasswordHash,
		&user.RefreshToken,
	)

	if err != nil {
		logger.Error("Failed to get user from DB", err, "username", username)
		return security.User{}, err
	}

	return user, nil
}

func (r *AuthRepository) SaveUserRefreshToken(ctx context.Context, user security.User) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		logger.Error("Failed to begin transaction", err)
		return err
	}

	defer func() {
		if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				logger.Error("Transaction rollback failed", rbErr)
			}
		}
	}()

	_, err = tx.ExecContext(
		ctx,
		setTokenQuery,
		user.Username,
		user.PasswordHash,
		user.RefreshToken,
	)

	if err != nil {
		logger.Error("Failed to save user to DB", err, "username", user.Username)
	}

	if err = tx.Commit(); err != nil {
		logger.Error("Transaction commit failed", err)
		return err
	}

	return nil
}

func (r *AuthRepository) InvalidateUserTokens(ctx context.Context, username string) error {
	_, err := r.db.ExecContext(ctx, invalidateQuery, username)
	if err != nil {
		logger.Error("Failed to invalidate tokens in DB", err, "username", username)
	}

	return err
}
