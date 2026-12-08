package repository_user

import (
	"context"
	"errors"
	"fmt"

	"url_shorter/internal/domain"
	core_errors "url_shorter/internal/errors"
	repository_url "url_shorter/internal/repository/url/postgres"

	"github.com/jackc/pgx/v5"
)

func (u *UserRepository) GetUserByUsername(ctx context.Context, username string) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, repository_url.Timeout)
	defer cancel()

	query := `
	SELECT id, username, created_at
	FROM users
	WHERE username=$1
	`

	row := u.pool.QueryRow(ctx, query, username)
	var userModel UserModel

	err := row.Scan(
		&userModel.ID,
		&userModel.Username,
		&userModel.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, core_errors.ErrUserNotFound
		}
		return domain.User{}, fmt.Errorf("scan error: %w", err)
	}

	userDomain, err := domain.NewUser(
		userModel.ID,
		userModel.Username,
		userModel.CreatedAt,
	)
	if err != nil {
		return domain.User{}, fmt.Errorf("failed to parse into userdomain %w", err)
	}

	return userDomain, nil
}
