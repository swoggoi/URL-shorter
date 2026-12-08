package url_service

import (
	"context"
	"fmt"
	"strconv"
)

func (s *UrlsService) DeleteUrl(ctx context.Context, id int, userID int) error {
	if _, err := s.GetUserUrl(ctx, id, userID); err != nil {
		return err
	}

	if err := s.repo.DeleteUrl(ctx, id); err != nil {
		return fmt.Errorf("delete url : %w", err)
	}

	if err := s.redis.DeleteUrl(strconv.Itoa(id)); err != nil {
		return fmt.Errorf("delete url cache : %w", err)
	}

	return nil
}
