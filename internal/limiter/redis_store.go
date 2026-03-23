package limiter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client redis.UniversalClient
	prefix string
}

func NewRedisStore(client redis.UniversalClient, prefix string) *RedisStore {
	if prefix == "" {
		prefix = "rate_limiter"
	}
	return &RedisStore{
		client: client,
		prefix: prefix,
	}
}

func (s *RedisStore) Evaluate(ctx context.Context, rule Rule, now time.Time) (Result, error) {
	blockKey, counterKey := s.keys(rule, now)

	retryAfter, err := s.client.TTL(ctx, blockKey).Result()
	if err != nil {
		return Result{}, err
	}
	if retryAfter > 0 {
		return Result{
			Allowed:    false,
			RetryAfter: retryAfter,
		}, nil
	}

	current, err := s.client.Incr(ctx, counterKey).Result()
	if err != nil {
		return Result{}, err
	}

	if current == 1 {
		if err := s.client.Expire(ctx, counterKey, rule.Window).Err(); err != nil {
			return Result{}, err
		}
	}

	if current > int64(rule.Limit) {
		if err := s.client.Set(ctx, blockKey, "1", rule.BlockDuration).Err(); err != nil {
			return Result{}, err
		}

		return Result{
			Allowed:    false,
			RetryAfter: rule.BlockDuration,
		}, nil
	}

	return Result{Allowed: true}, nil
}

func (s *RedisStore) keys(rule Rule, now time.Time) (string, string) {
	bucket := now.UnixNano() / rule.Window.Nanoseconds()
	base := fmt.Sprintf("%s:%s", s.prefix, rule.Key)
	return base + ":block", fmt.Sprintf("%s:counter:%d", base, bucket)
}
