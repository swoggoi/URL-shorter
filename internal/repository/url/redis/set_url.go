package redis

import (
	"encoding/json"
	"fmt"
	"time"

	"url_shorter/internal/domain"
)

func (r *UrlRedisRepository) SetUrl(alias string, originalURL domain.Url) error {
	data, err := json.Marshal(originalURL)
	if err != nil {
		return fmt.Errorf("json marshal : %w", err)
	}

	return r.client.Set(r.urlKey(alias), data, 24*time.Hour).Err()
}
