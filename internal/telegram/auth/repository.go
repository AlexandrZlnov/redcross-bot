package auth

import (
	"context"
	"database/sql"
	"rrc-bot/internal/logger"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	logger.Info("Creating new PostgresRepository")
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) GetUser(username string) (User, error) {
	query := `
		SELECT username, password_hash, refresh_token 
		FROM users 
		WHERE username = $1
	`

	var user User
	err := r.db.QueryRowContext(context.Background(), query, username).Scan(
		&user.Username,
		&user.PasswordHash,
		&user.RefreshToken,
	)

	if err != nil {
		logger.Error("Failed to get user from DB", err, "username", username)
		return User{}, err
	}

	return user, nil
}

func (r *PostgresRepository) SaveUserRefreshToken(user User) error {
	query := `
		INSERT INTO users (username, password_hash, refresh_token)
		VALUES ($1, $2, $3)
		ON CONFLICT (username) 
		DO UPDATE SET 
			password_hash = EXCLUDED.password_hash,
			refresh_token = EXCLUDED.refresh_token,
			updated_at = NOW()
	`

	_, err := r.db.ExecContext(
		context.Background(),
		query,
		user.Username,
		user.PasswordHash,
		user.RefreshToken,
	)

	if err != nil {
		logger.Error("Failed to save user to DB", err, "username", user.Username)
	}

	return err
}
func (r *PostgresRepository) InvalidateUserTokens(ctx context.Context, username string) error {
	query := `
		UPDATE users
		SET refresh_token = '', password_hash = password_hash, updated_at = NOW()
		WHERE username = $1
	`

	_, err := r.db.ExecContext(ctx, query, username)
	if err != nil {
		logger.Error("Failed to invalidate tokens in DB", err, "username", username)
	}
	return err
}
