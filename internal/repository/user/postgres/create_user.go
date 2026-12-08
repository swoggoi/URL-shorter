package repository_user

import (
	"context"
	"fmt"

	"url_shorter/internal/domain"
	repository_url "url_shorter/internal/repository/url/postgres"
)

func (u *UserRepository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, repository_url.Timeout)
	defer cancel()

	query := `
	INSERT INTO users (username)
	VALUES ($1)
	RETURNING id, username, created_at
	`

	row := u.pool.QueryRow(ctx, query, user.Username)
	var userModel domain.User

	err := row.Scan(
		&userModel.ID,
		&userModel.Username,
		&userModel.CreatedAt,
	)
	if err != nil {
		return domain.User{}, fmt.Errorf("scan error %w", err)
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
