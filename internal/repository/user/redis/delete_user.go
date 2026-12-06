package redis

func (r *UserRedisRepository) DeleteUser(id int) error {
	key := r.userKey(id)

	return r.client.Del(key).Err()
}
