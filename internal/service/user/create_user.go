package user_service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"url_shorter/internal/domain"
)

func (s *UsersService) CreateUser(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	user.Username = strings.TrimSpace(user.Username)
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
