package redis

func (r *UrlRedisRepository) DeleteUrl(alias string) error {
	return r.client.Del(r.urlKey(alias)).Err()
}
