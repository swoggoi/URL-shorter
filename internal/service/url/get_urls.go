package url_service

import (
	"context"
	"fmt"
	"url_shorter/internal/domain"
)

func (s *UrlsService) GetUrls(
	ctx context.Context,
	userId *int,
	limit *int,
	offset *int,
) ([]domain.Url, error) {
	urls, err := s.repo.GetUrls(ctx, userId, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get urls : %w", err)
	}

	return urls, nil
}
