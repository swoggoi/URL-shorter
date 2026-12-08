package repository_url

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (u *UrlRepository) DeleteUrl(ctx context.Context, id int) error {
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()

	query := `
	DELETE FROM urls
	WHERE id=$1
	`

	cmTag, err := u.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}
	if cmTag.RowsAffected() == 0 {
		return fmt.Errorf("url with id=%d: %w", id, pgx.ErrNoRows)
	}

	return nil
}
