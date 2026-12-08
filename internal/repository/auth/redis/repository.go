package redis

import (
	"errors"
	"fmt"
	"time"

	core_errors "url_shorter/internal/errors"

	"github.com/go-redis/redis"
)

type RefreshRepository struct {
	client *redis.Client
}

func NewRefreshRepository(client *redis.Client) *RefreshRepository {
	return &RefreshRepository{
		client: client,
	}
}

func (r *RefreshRepository) Save(jti string, userID int, ttl time.Duration) error {
	if err := r.client.Set(r.refreshKey(jti), userID, ttl).Err(); err != nil {
		return fmt.Errorf("save refresh token: %w", err)
	}

	return nil
}

func (r *RefreshRepository) Get(jti string) (int, error) {
	userID, err := r.client.Get(r.refreshKey(jti)).Int()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, core_errors.ErrRefreshNotFound
		}
		return 0, fmt.Errorf("get refresh token: %w", err)
	}

	return userID, nil
}

func (r *RefreshRepository) Delete(jti string) error {
	if err := r.client.Del(r.refreshKey(jti)).Err(); err != nil {
		return fmt.Errorf("delete refresh token: %w", err)
	}

	return nil
}

func (r *RefreshRepository) refreshKey(jti string) string {
	return fmt.Sprintf("refresh:%s", jti)
}
