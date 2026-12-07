package transport_url

import (
	"context"
	"url_shorter/internal/domain"
)

type UrlService interface {
	CreateUrl(ctx context.Context, url domain.Url) (domain.Url, error)
	DeleteUrl(ctx context.Context, id int) error
	GetUrl(ctx context.Context, id int) (domain.Url, error)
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
