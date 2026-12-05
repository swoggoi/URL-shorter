package repository_user

import "github.com/jackc/pgx/v5/pgxpool"

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepositor(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		pool: pool,
	}
}
