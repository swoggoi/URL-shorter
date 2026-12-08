package user_service

import (
	"context"
	"fmt"
	"log"
	"strings"

	"url_shorter/internal/domain"
	core_errors "url_shorter/internal/errors"
)

func (s *UsersService) UpdateUser(
	ctx context.Context,
	id int,
	user domain.User,
) (domain.User, error) {
	user.Username = strings.TrimSpace(user.Username)
	if user.Username == "" {
		return domain.User{}, core_errors.ErrEmptyUsername
	}

	updatedUser, err := s.repo.UpdateUser(ctx, id, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("update user: %w", err)
	}
	if err := s.redis.DeleteUser(id); err != nil {
		log.Printf("failed to invalidate user cache in redis: %v", err)
	}

	return updatedUser, nil
}
