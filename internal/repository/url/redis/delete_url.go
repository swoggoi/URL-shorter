package redis

func (r *UrlRedisRepository) DeleteUser(alias string) error {
	return r.client.Del(r.urlKey(alias)).Err()
}
