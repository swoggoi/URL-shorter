package transport_user

import (
	"context"
	"net/http"

	core_http_middleware "url_shorter/internal/core/middleware"
	"url_shorter/internal/domain"
)

type UserService interface {
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)
	DeleteUser(ctx context.Context, id int) error
	GetUser(ctx context.Context, id int) (domain.User, error)
	GetUsers(ctx context.Context, limit *int, offset *int) ([]domain.User, error)
	UpdateUser(ctx context.Context, id int, user domain.User) (domain.User, error)
}

type Handler struct {
	service UserService
}

func NewHandler(service UserService) *Handler {
	return &Handler{
		service: service,
	}
}

func requireSelf(w http.ResponseWriter, r *http.Request, id int) bool {
	currentUserID, ok := core_http_middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return false
	}
	if currentUserID != id {
		http.Error(w, "forbidden", http.StatusForbidden)
		return false
	}

	return true
}
