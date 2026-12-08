package auth_service

import (
	"context"
	"errors"
	"strings"
	"time"

	"url_shorter/internal/domain"
	core_errors "url_shorter/internal/errors"
)

func (s *AuthService) Login(ctx context.Context, username string) (TokenPair, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return TokenPair{}, core_errors.ErrEmptyUsername
	}

	user, err := s.users.GetUserByUsername(ctx, username)
	if err != nil {
		if !errors.Is(err, core_errors.ErrUserNotFound) {
			return TokenPair{}, err
		}

		user, err = s.users.CreateUser(ctx, domain.User{
			Username:  username,
			CreatedAt: time.Now(),
		})
		if err != nil {
			user, err = s.users.GetUserByUsername(ctx, username)
			if err != nil {
				return TokenPair{}, err
			}
		}
	}

	return s.issue(user.ID)
}
