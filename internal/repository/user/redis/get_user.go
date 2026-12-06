package redis

import (
	"encoding/json"
	"errors"
	"url_shorter/internal/domain"
	core_errors "url_shorter/internal/errors"

	"github.com/go-redis/redis"
)

func (r *UserRedisRepository) GetUser(id int) (domain.User, error) {
	key := r.userKey(id)

	data, err := r.client.Get(key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return domain.User{}, core_errors.ErrRedisNotFound
		}
		return domain.User{}, err
	}

	var user domain.User

	if err := json.Unmarshal(data, &user); err != nil {
		return domain.User{}, err
	}

	return user, err
}
