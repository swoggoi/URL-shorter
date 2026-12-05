package repository_url

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UrlRepository struct {
	pool *pgxpool.Pool
}

func NewUrlRepositor(pool *pgxpool.Pool) *UrlRepository {
	return &UrlRepository{
		pool: pool,
	}
}

var Timeout = 5 * time.Second
