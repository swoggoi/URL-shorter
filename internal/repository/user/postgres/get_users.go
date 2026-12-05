package repository_user

import (
	"context"
	"fmt"
	"url_shorter/internal/domain"
	repository_url "url_shorter/internal/repository/url/postgres"
)

func (u *UserRepository) GetUsers(ctx context.Context, limit *int, offset *int) ([]domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, repository_url.Timeout)
	defer cancel()

	query := `
	SELECT *
	FROM users
	ORDER BY id ASC
	LIMIT $1
	OFFSET $2;
	`

	rows, err := u.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("selected users: %w", err)
	}
	defer rows.Close()

	var userModels []UserModel

	for rows.Next() {
		var userModel UserModel
		err := rows.Scan(
			&userModel.ID,
			&userModel.Username,
			&userModel.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan users: %w", err)
		}
		userModels = append(userModels, userModel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("next rows: %w", err)
	}

	domainUsers := userDomainsFromModels(userModels)

	return domainUsers, nil
}
