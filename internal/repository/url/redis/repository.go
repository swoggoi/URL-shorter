package redis

import (
	"fmt"

	"github.com/go-redis/redis"
)

type UrlRedisRepository struct {
	client *redis.Client
}

func NewUrlRedisRepository(client *redis.Client) *UrlRedisRepository {
	return &UrlRedisRepository{
		client: client,
	}
}

func (r *UrlRedisRepository) urlKey(alias string) string {
	return fmt.Sprintf("url:%s", alias)
}
