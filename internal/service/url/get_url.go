package url_service

import (
	"context"
	"fmt"
	"strconv"
	"url_shorter/internal/domain"
)

func (s *UrlsService) GetUrl(ctx context.Context, id int) (domain.Url, error) {
	key := strconv.Itoa(id)

	cachedUrl, err := s.redis.GetUrl(key)
	if err == nil {
		return domain.Url{
			ID:  id,
			Url: cachedUrl,
		}, nil
	}
	url, err := s.repo.GetUrl(ctx, id)
	if err != nil {
		return domain.Url{}, fmt.Errorf("get url : %w", err)
	}

	s.redis.SetUrl(key, url)

	return url, nil
}
