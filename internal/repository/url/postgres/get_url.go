package repository_url

import (
	"context"
	"errors"
	"fmt"

	"url_shorter/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (u *UrlRepository) GetUrl(ctx context.Context, id int) (domain.Url, error) {
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()

	query := `
	SELECT id, url, created_at, expired_at, author_user_id
	FROM urls
	WHERE id=$1
	`

	row := u.pool.QueryRow(ctx, query, id)

	var urlModel UrlModel

	err := row.Scan(
		&urlModel.ID,
		&urlModel.Url,
		&urlModel.CreatedAt,
		&urlModel.ExpiredAt,
		&urlModel.AuthorUserID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Url{}, fmt.Errorf("url with id=%d : %w", id, err)
		}
		return domain.Url{}, fmt.Errorf("scan error: %w", err)
	}

	return urlDomainFromModel(urlModel), nil
}
