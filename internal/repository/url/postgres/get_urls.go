package repository_url

import (
	"context"
	"fmt"

	"url_shorter/internal/domain"
)

func (u *UrlRepository) GetUrls(ctx context.Context, userId *int, limit *int, offset *int) ([]domain.Url, error) {
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()

	query := `
	SELECT id, url, created_at, expired_at, author_user_id
	FROM urls
	%s
	ORDER BY id ASC
	LIMIT $1
	OFFSET $2;
	`

	args := []any{limit, offset}
	if userId != nil {
		query = fmt.Sprintf(query, "WHERE author_user_id=$3")
		args = append(args, userId)
	} else {
		query = fmt.Sprintf(query, "")
	}

	rows, err := u.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("selected urls: %w", err)
	}
	defer rows.Close()

	var urlsModels []UrlModel

	for rows.Next() {
		var urlModel UrlModel
		err := rows.Scan(
			&urlModel.ID,
			&urlModel.Url,
			&urlModel.CreatedAt,
			&urlModel.ExpiredAt,
			&urlModel.AuthorUserID,
		)
		if err != nil {
			return nil, fmt.Errorf("scan urls: %w", err)
		}

		urlsModels = append(urlsModels, urlModel)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("next rows: %w", err)
	}

	return urlDomainsFromModel(urlsModels), nil
}
