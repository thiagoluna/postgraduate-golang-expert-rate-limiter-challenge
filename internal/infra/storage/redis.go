package storage

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	counterPrefix = "ratelimit:count:"
	blockPrefix   = "ratelimit:block:"
)

type RedisStorage struct {
	client *redis.Client
}

func NewRedisStorage(client *redis.Client) *RedisStorage {
	return &RedisStorage{client: client}
}

func (s *RedisStorage) Increment(ctx context.Context, key string, window time.Duration) (int, error) {
	counterKey := counterPrefix + key
	// INCR + EXPIRE NX na mesma transação: o TTL só é definido na criação do contador.
	pipe := s.client.TxPipeline()
	incr := pipe.Incr(ctx, counterKey)
	pipe.ExpireNX(ctx, counterKey, window)
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, err
	}
	return int(incr.Val()), nil
}

func (s *RedisStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	return s.client.Set(ctx, blockPrefix+key, 1, duration).Err()
}

func (s *RedisStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	exists, err := s.client.Exists(ctx, blockPrefix+key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}
