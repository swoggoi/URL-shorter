package redis

import (
	"encoding/json"
	"errors"
	"fmt"

	"url_shorter/internal/domain"
	core_errors "url_shorter/internal/errors"

	"github.com/go-redis/redis"
)

func (r *UrlRedisRepository) GetUrl(alias string) (domain.Url, error) {
	data, err := r.client.Get(r.urlKey(alias)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return domain.Url{}, core_errors.ErrRedisNotFound
		}
		return domain.Url{}, fmt.Errorf("redis get link: %w", err)
	}

	var url domain.Url
	if err := json.Unmarshal(data, &url); err != nil {
		return domain.Url{}, fmt.Errorf("json unmarshal : %w", err)
	}

	return url, nil
}
