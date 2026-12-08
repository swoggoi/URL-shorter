package auth_service

import (
	"context"
	"time"

	"url_shorter/internal/domain"
)

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}

type UserRepository interface {
	GetUserByUsername(ctx context.Context, username string) (domain.User, error)
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)
}

type RefreshRepository interface {
	Save(jti string, userID int, ttl time.Duration) error
	Get(jti string) (int, error)
	Delete(jti string) error
}

type TokenService interface {
	GenerateAccess(userID int) (string, error)
	GenerateRefresh(userID int) (string, string, error)
	ParseRefresh(token string) (int, string, error)
	AccessTTL() time.Duration
	RefreshTTL() time.Duration
}

type AuthService struct {
	users   UserRepository
	refresh RefreshRepository
	tokens  TokenService
}

func NewAuthService(
	users UserRepository,
	refresh RefreshRepository,
	tokens TokenService,
) *AuthService {
	return &AuthService{
		users:   users,
		refresh: refresh,
		tokens:  tokens,
	}
}

func (s *AuthService) issue(userID int) (TokenPair, error) {
	accessToken, err := s.tokens.GenerateAccess(userID)
	if err != nil {
		return TokenPair{}, err
	}

	refreshToken, jti, err := s.tokens.GenerateRefresh(userID)
	if err != nil {
		return TokenPair{}, err
	}

	if err := s.refresh.Save(jti, userID, s.tokens.RefreshTTL()); err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.tokens.AccessTTL().Seconds()),
	}, nil
}
