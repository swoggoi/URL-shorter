package auth_service

import (
	"context"
	"errors"

	core_errors "url_shorter/internal/errors"
)

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	userID, jti, err := s.tokens.ParseRefresh(refreshToken)
	if err != nil {
		return TokenPair{}, err
	}

	storedUserID, err := s.refresh.Get(jti)
	if err != nil {
		if errors.Is(err, core_errors.ErrRefreshNotFound) {
			return TokenPair{}, core_errors.ErrInvalidToken
		}
		return TokenPair{}, err
	}
	if storedUserID != userID {
		return TokenPair{}, core_errors.ErrInvalidToken
	}

	if err := s.refresh.Delete(jti); err != nil {
		return TokenPair{}, err
	}

	return s.issue(userID)
}
