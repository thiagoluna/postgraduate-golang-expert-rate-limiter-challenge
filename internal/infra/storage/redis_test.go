package storage

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

// Teste de integração: roda apenas quando REDIS_ADDR aponta para um Redis acessível
// (o serviço "test" do docker-compose já configura isso).
func newTestRedisStorage(t *testing.T) *RedisStorage {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("REDIS_ADDR not set, skipping Redis integration test")
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	if err := client.Ping(context.Background()).Err(); err != nil {
		t.Skipf("Redis not available at %s: %v", addr, err)
	}
	t.Cleanup(func() { client.Close() })
	return NewRedisStorage(client)
}

func TestRedisIncrementExpiresAfterWindow(t *testing.T) {
	s := newTestRedisStorage(t)
	ctx := context.Background()
	key := "test:increment:" + time.Now().Format(time.RFC3339Nano)

	for i := 1; i <= 3; i++ {
		count, err := s.Increment(ctx, key, time.Second)
		assert.Nil(t, err)
		assert.Equal(t, i, count)
	}

	time.Sleep(1100 * time.Millisecond)
	count, err := s.Increment(ctx, key, time.Second)
	assert.Nil(t, err)
	assert.Equal(t, 1, count)
}

func TestRedisBlock(t *testing.T) {
	s := newTestRedisStorage(t)
	ctx := context.Background()
	key := "test:block:" + time.Now().Format(time.RFC3339Nano)

	blocked, err := s.IsBlocked(ctx, key)
	assert.Nil(t, err)
	assert.False(t, blocked)

	assert.Nil(t, s.Block(ctx, key, time.Second))
	blocked, _ = s.IsBlocked(ctx, key)
	assert.True(t, blocked)

	time.Sleep(1100 * time.Millisecond)
	blocked, _ = s.IsBlocked(ctx, key)
	assert.False(t, blocked)
}
