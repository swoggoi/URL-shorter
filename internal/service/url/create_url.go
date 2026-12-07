package url_service

import (
	"context"
	"fmt"
	"strconv"
	"time"
	"url_shorter/internal/domain"
)

func (s *UrlsService) CreateUrl(ctx context.Context, url domain.Url) (domain.Url, error) {
	if url.CreatedAt.IsZero() {
		url.CreatedAt = time.Now()
	}
	if err := url.Validate(); err != nil {
		return domain.Url{}, fmt.Errorf("validate url from domain : %w", err)
	}
	createdUrl, err := s.repo.CreateUrl(ctx, url)
	if err != nil {
		return domain.Url{}, fmt.Errorf("created url: %w", err)
	}
	s.redis.SetUrl(strconv.Itoa(createdUrl.ID), createdUrl)

	return createdUrl, nil
}
