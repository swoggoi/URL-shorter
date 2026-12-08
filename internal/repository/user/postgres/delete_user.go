package repository_user

import (
	"context"
	"fmt"

	repository_url "url_shorter/internal/repository/url/postgres"

	"github.com/jackc/pgx/v5"
)

func (u *UserRepository) DeleteUser(ctx context.Context, id int) error {
	ctx, cancel := context.WithTimeout(ctx, repository_url.Timeout)
	defer cancel()

	query := `
	DELETE FROM users
	WHERE id=$1
	`
	cmTag, err := u.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}
	if cmTag.RowsAffected() == 0 {
		return fmt.Errorf("user with id=%d: %w", id, pgx.ErrNoRows)
	}
	return nil
}
