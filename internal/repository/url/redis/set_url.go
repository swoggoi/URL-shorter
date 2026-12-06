package redis

import (
	"time"
	"url_shorter/internal/domain"
)

func (r *UrlRedisRepository) SetUrl(alias string, originalURL domain.Url) error {
	return r.client.Set(r.urlKey(alias), originalURL, 24*time.Hour).Err()
}
