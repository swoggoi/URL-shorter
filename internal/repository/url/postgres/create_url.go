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
	INSERT INTO urls (url)
	VALUES ($1)
	RETURNING id, url, created_at, expired_at
	`
	row := u.pool.QueryRow(ctx, query, url.Url)
	var urlModel domain.Url

	err := row.Scan(
		&urlModel.ID,
		&urlModel.Url,
		&urlModel.CreatedAt,
		&urlModel.ExpiredAt,
	)
	if err != nil {
		return domain.Url{}, fmt.Errorf("scan error: %w", err)
	}

	urlDomain, _ := domain.NewUrl(
		urlModel.ID,
		urlModel.Url,
		urlModel.CreatedAt,
		urlModel.ExpiredAt,
	)

	return urlDomain, nil
}
