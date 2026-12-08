package url_service

import (
	"context"

	"url_shorter/internal/domain"
)

type UrlsService struct {
	repo  UrlRepository
	redis UrlRedisRepository
}

type UrlRepository interface {
	CreateUrl(ctx context.Context, url domain.Url) (domain.Url, error)
	DeleteUrl(ctx context.Context, id int) error
	GetUrl(ctx context.Context, id int) (domain.Url, error)
	GetUrls(ctx context.Context, userId *int, limit *int, offset *int) ([]domain.Url, error)
}

type UrlRedisRepository interface {
	SetUrl(alias string, originalURL domain.Url) error
	GetUrl(alias string) (domain.Url, error)
	DeleteUrl(alias string) error
}

func NewUrlsService(repo UrlRepository, rdb UrlRedisRepository) *UrlsService {
	return &UrlsService{
		repo:  repo,
		redis: rdb,
	}
}
