package redis

import (
	"encoding/json"
	"fmt"
	"time"
	"url_shorter/internal/domain"
)

func (r *UserRedisRepository) SetUser(user domain.User) error {
	data, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("json marshal : %w", err)
	}
	key := r.userKey(user.ID)
	return r.client.Set(key, data, 10*time.Minute).Err()
}
