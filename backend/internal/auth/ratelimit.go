package auth

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// RedisRateLimiter implements a fixed-window counter in Redis.
type RedisRateLimiter struct {
	client *goredis.Client
}

func NewRedisRateLimiter(client *goredis.Client) *RedisRateLimiter {
	return &RedisRateLimiter{client: client}
}

func (r *RedisRateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	if r == nil || r.client == nil {
		// No Redis configured in local/degraded mode; allow only when explicitly nil.
		return true, nil
	}
	count, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		return false, err
	}
	if count == 1 {
		_ = r.client.Expire(ctx, key, window).Err()
	}
	return int(count) <= limit, nil
}