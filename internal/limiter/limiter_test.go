package limiter_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/thiagoluna/postgraduate-golang-expert-rate-limiter-challenge/internal/infra/storage"
	"github.com/thiagoluna/postgraduate-golang-expert-rate-limiter-challenge/internal/limiter"
)

const ip = "192.168.0.1"

func allowN(t *testing.T, l *limiter.RateLimiter, ip, token string, n int) {
	for i := 0; i < n; i++ {
		allowed, err := l.Allow(context.Background(), ip, token)
		assert.Nil(t, err)
		assert.True(t, allowed, "request %d should be allowed", i+1)
	}
}

func TestIPLimit(t *testing.T) {
	l := limiter.NewRateLimiter(storage.NewMemoryStorage(), 5, nil, time.Minute)

	allowN(t, l, ip, "", 5)

	allowed, err := l.Allow(context.Background(), ip, "")
	assert.Nil(t, err)
	assert.False(t, allowed)

	// outro IP tem seu próprio limite
	allowN(t, l, "10.0.0.1", "", 5)
}

func TestTokenOverridesIPWithHigherLimit(t *testing.T) {
	l := limiter.NewRateLimiter(storage.NewMemoryStorage(), 2, map[string]int{"abc123": 10}, time.Minute)

	allowN(t, l, ip, "abc123", 10)

	allowed, _ := l.Allow(context.Background(), ip, "abc123")
	assert.False(t, allowed, "token limit (10) should be respected, not the IP limit (2)")
}

func TestTokenOverridesIPWithLowerLimit(t *testing.T) {
	l := limiter.NewRateLimiter(storage.NewMemoryStorage(), 10, map[string]int{"abc123": 1}, time.Minute)

	allowN(t, l, ip, "abc123", 1)

	allowed, _ := l.Allow(context.Background(), ip, "abc123")
	assert.False(t, allowed, "token limit (1) should be respected, not the IP limit (10)")

	// sem token, o mesmo IP continua com seu próprio limite
	allowN(t, l, ip, "", 10)
}

func TestUnknownTokenFallsBackToIP(t *testing.T) {
	l := limiter.NewRateLimiter(storage.NewMemoryStorage(), 2, map[string]int{"abc123": 10}, time.Minute)

	allowN(t, l, ip, "unknown", 2)

	allowed, _ := l.Allow(context.Background(), ip, "unknown")
	assert.False(t, allowed)
}

func TestStaysBlockedDuringBlockDuration(t *testing.T) {
	l := limiter.NewRateLimiter(storage.NewMemoryStorage(), 1, nil, 3*time.Second)

	allowN(t, l, ip, "", 1)
	allowed, _ := l.Allow(context.Background(), ip, "")
	assert.False(t, allowed)

	// a janela de 1s já passou, mas o bloqueio de 3s continua valendo
	time.Sleep(1100 * time.Millisecond)
	allowed, _ = l.Allow(context.Background(), ip, "")
	assert.False(t, allowed)
}

func TestUnblocksAfterBlockDuration(t *testing.T) {
	l := limiter.NewRateLimiter(storage.NewMemoryStorage(), 1, nil, 1500*time.Millisecond)

	allowN(t, l, ip, "", 1)
	allowed, _ := l.Allow(context.Background(), ip, "")
	assert.False(t, allowed)

	time.Sleep(1600 * time.Millisecond)
	allowN(t, l, ip, "", 1)
}
