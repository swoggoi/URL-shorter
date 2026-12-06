package redis

import (
	"fmt"

	"github.com/go-redis/redis"
)

type UserRedisRepository struct {
	client *redis.Client
}

func NewUserRedisRepository(client *redis.Client) *UserRedisRepository {
	return &UserRedisRepository{
		client: client,
	}
}

func (r *UserRedisRepository) userKey(id int) string {
	return fmt.Sprintf("user:%d", id)
}
