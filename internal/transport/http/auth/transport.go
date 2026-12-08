package transport_auth

import (
	"context"

	auth_service "url_shorter/internal/service/auth"
)

type AuthService interface {
	Login(ctx context.Context, username string) (auth_service.TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (auth_service.TokenPair, error)
	Logout(ctx context.Context, refreshToken string) error
}

type Handler struct {
	service AuthService
}

func NewHandler(service AuthService) *Handler {
	return &Handler{
		service: service,
	}
}
