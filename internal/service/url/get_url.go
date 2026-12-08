package url_service

import (
	"context"
	"fmt"
	"strconv"

	"url_shorter/internal/domain"
	core_errors "url_shorter/internal/errors"
)

func (s *UrlsService) GetUrl(ctx context.Context, id int) (domain.Url, error) {
	key := strconv.Itoa(id)

	cachedUrl, err := s.redis.GetUrl(key)
	if err == nil {
		return cachedUrl, nil
	}

	url, err := s.repo.GetUrl(ctx, id)
	if err != nil {
		return domain.Url{}, fmt.Errorf("get url : %w", err)
	}

	_ = s.redis.SetUrl(key, url)

	return url, nil
}

func (s *UrlsService) GetUserUrl(ctx context.Context, id int, userID int) (domain.Url, error) {
	url, err := s.GetUrl(ctx, id)
	if err != nil {
		return domain.Url{}, err
	}

	if url.AuthorUserID == nil || *url.AuthorUserID != userID {
		return domain.Url{}, core_errors.ErrForbidden
	}

	return url, nil
}
