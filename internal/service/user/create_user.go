package user_service

import (
	"context"
	"fmt"
	"url_shorter/internal/domain"
)

func (s *UsersService) CreateUser(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	if err := user.Validate(); err != nil {
		return domain.User{}, fmt.Errorf("validate user from domain: %w", err)
	}
	createdUser, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("created user: %w", err)
	}
	s.redis.SetUser(createdUser)

	return createdUser, nil
}
