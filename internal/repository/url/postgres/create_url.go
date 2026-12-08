package repository_url

import (
	"context"
	"fmt"

	"url_shorter/internal/domain"
)

func (u *UrlRepository) CreateUrl(ctx context.Context, url domain.Url) (domain.Url, error) {
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()

	query := `
	INSERT INTO urls (url, expired_at, author_user_id)
	VALUES ($1, $2, $3)
	RETURNING id, url, created_at, expired_at, author_user_id
	`

	row := u.pool.QueryRow(ctx, query, url.Url, url.ExpiredAt, url.AuthorUserID)
	var urlModel UrlModel

	err := row.Scan(
		&urlModel.ID,
		&urlModel.Url,
		&urlModel.CreatedAt,
		&urlModel.ExpiredAt,
		&urlModel.AuthorUserID,
	)
	if err != nil {
		return domain.Url{}, fmt.Errorf("scan error: %w", err)
	}

	urlDomain, err := domain.NewUrl(
		urlModel.ID,
		urlModel.Url,
		urlModel.CreatedAt,
		urlModel.ExpiredAt,
		urlModel.AuthorUserID,
	)
	if err != nil {
		return domain.Url{}, fmt.Errorf("failed to parse into urldomain %w", err)
	}

	return urlDomain, nil
}
