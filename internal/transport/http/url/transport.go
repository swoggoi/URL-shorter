package transport_url

import (
	"context"
	"net/http"

	core_http_middleware "url_shorter/internal/core/middleware"
	"url_shorter/internal/domain"
)

type UrlService interface {
	CreateUrl(ctx context.Context, url domain.Url) (domain.Url, error)
	DeleteUrl(ctx context.Context, id int, userID int) error
	GetUrl(ctx context.Context, id int) (domain.Url, error)
	GetUserUrl(ctx context.Context, id int, userID int) (domain.Url, error)
	GetUrls(ctx context.Context, userId *int, limit *int, offset *int) ([]domain.Url, error)
}

type Handler struct {
	service UrlService
}

func NewHandler(service UrlService) *Handler {
	return &Handler{
		service: service,
	}
}

func currentUserID(w http.ResponseWriter, r *http.Request) (int, bool) {
	userID, ok := core_http_middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return 0, false
	}

	return userID, true
}
