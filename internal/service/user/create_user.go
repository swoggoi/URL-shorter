package user_service

import (
	"context"
	"fmt"
	"time"
	"url_shorter/internal/domain"
)

func (s *UsersService) CreateUser(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now()
	}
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
