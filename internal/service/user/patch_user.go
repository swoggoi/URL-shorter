package user_service

import (
	"context"
	"fmt"
	"log"
	"url_shorter/internal/domain"
)

func (s *UsersService) UpdateUser(
	ctx context.Context,
	id int,
	user domain.User,
) (domain.User, error) {
	updatedUser, err := s.repo.UpdateUser(ctx, id, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("update user: %w", err)
	}
	if err := s.redis.DeleteUser(id); err != nil {
		log.Printf("failed to invalidate user cache in redis: %v", err)
	}

	return updatedUser, nil
}
