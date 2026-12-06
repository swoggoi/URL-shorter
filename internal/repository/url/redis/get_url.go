package redis

import (
	"errors"
	"fmt"
	core_errors "url_shorter/internal/errors"

	"github.com/go-redis/redis"
)

func (r *UrlRedisRepository) GetUrl(alias string) (string, error) {
	url, err := r.client.Get(r.urlKey(alias)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", core_errors.ErrRedisNotFound
		}
		return "", fmt.Errorf("redis get link: %w", err)
	}
	return url, nil
}
