package ratelimit

import (
	"fmt"
	"time"

	"github.com/go-redis/redis"
)

type RateLimiter struct {
	client *redis.Client
	limit  int64         // кол-во штук
	window time.Duration // за какое время
}

func NewRateLimiter(
	client *redis.Client,
	limit int64,
	window time.Duration,
) *RateLimiter {
	return &RateLimiter{
		client: client,
		limit:  limit,
		window: window,
	}
}

func (rl *RateLimiter) Allow(ip string) (bool, error) {
	key := fmt.Sprintf("rate:%s", ip)

	count, err := rl.client.Incr(key).Result()
	if err != nil {
		return false, fmt.Errorf("redis incr: %w", err)
	}
	if count == 1 {
		if err := rl.client.Expire(key, rl.window).Err(); err != nil {
			return false, fmt.Errorf("redis expire: %w", err)
		}
	}

	return count <= rl.limit, nil
}
