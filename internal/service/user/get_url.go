package user_service

import (
	"context"
	"fmt"
	"url_shorter/internal/domain"
)

func (s *UsersService) GetUser(ctx context.Context, id int) (domain.User, error) {

	cachedUser, err := s.redis.GetUser(id)
	if err == nil {
		return cachedUser, nil
	}

	user, err := s.repo.GetUser(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", err)
	}
	s.redis.SetUser(user)

	return user, nil
}
