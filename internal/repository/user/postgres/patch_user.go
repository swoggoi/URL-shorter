package repository_user

import (
	"context"
	"errors"
	"fmt"
	"url_shorter/internal/domain"
	repository_url "url_shorter/internal/repository/url/postgres"

	"github.com/jackc/pgx/v5"
)

func (u *UserRepository) UpdateUser(ctx context.Context, id int, user domain.User) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, repository_url.Timeout)
	defer cancel()

	query := `
	UPDATE users
	SET username=$1
	WHERE id=$2
	RETURNING
		id,
		username,
		created_at
	`

	row := u.pool.QueryRow(ctx, query, user.Username, id)

	var userModel UserModel

	err := row.Scan(
		&userModel.ID,
		&userModel.Username,
		&userModel.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, fmt.Errorf("user with id=%d concurently accessed : %w", id, err)
		}
		return domain.User{}, fmt.Errorf("scan error : %w", err)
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
