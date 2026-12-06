package url_service

import (
	"context"
	"fmt"
	"strconv"
)

func (s *UrlsService) DeleteUrl(ctx context.Context, id int) error {
	_, err := s.repo.GetUrl(ctx, id)
	if err != nil {
		return fmt.Errorf("get url: %w", err)
	}

	if err := s.repo.DeleteUrl(ctx, id); err != nil {
		return fmt.Errorf("delete url : %w", err)
	}

	return s.redis.DeleteUrl(strconv.Itoa(id))

}
