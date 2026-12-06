package user_service

import (
	"context"
	"url_shorter/internal/domain"
)

type UsersService struct {
	repo  UserRepository
	redis UserRedisRepository
}

type UserRepository interface {
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)
	DeleteUser(ctx context.Context, id int) error
	GetUser(ctx context.Context, id int) (domain.User, error)
	GetUsers(ctx context.Context, limit *int, offset *int) ([]domain.User, error)
	UpdateUser(ctx context.Context, id int, user domain.User) (domain.User, error)
}

type UserRedisRepository interface {
	SetUser(user domain.User) error
	GetUser(id int) (domain.User, error)
	DeleteUser(id int) error
}

func NewUsersService(repo UserRepository, redis UserRedisRepository) *UsersService {
	return &UsersService{
		repo:  repo,
		redis: redis,
	}
}
