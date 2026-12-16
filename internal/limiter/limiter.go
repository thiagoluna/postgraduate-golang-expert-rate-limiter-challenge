package limiter

import (
	"context"
	"time"
)

const window = time.Second

type RateLimiter struct {
	storage       StorageStrategy
	ipLimit       int
	tokenLimits   map[string]int
	blockDuration time.Duration
}

func NewRateLimiter(storage StorageStrategy, ipLimit int, tokenLimits map[string]int, blockDuration time.Duration) *RateLimiter {
	return &RateLimiter{
		storage:       storage,
		ipLimit:       ipLimit,
		tokenLimits:   tokenLimits,
		blockDuration: blockDuration,
	}
}

// Allow informa se a requisição pode seguir.
// Um token configurado tem precedência sobre o IP; tokens desconhecidos
// (ou ausentes) são limitados pelo IP.
func (l *RateLimiter) Allow(ctx context.Context, ip, token string) (bool, error) {
	key, limit := l.resolve(ip, token)

	blocked, err := l.storage.IsBlocked(ctx, key)
	if err != nil {
		return false, err
	}
	if blocked {
		return false, nil
	}

	count, err := l.storage.Increment(ctx, key, window)
	if err != nil {
		return false, err
	}
	if count > limit {
		if err := l.storage.Block(ctx, key, l.blockDuration); err != nil {
			return false, err
		}
		return false, nil
	}
	return true, nil
}

func (l *RateLimiter) resolve(ip, token string) (string, int) {
	if limit, ok := l.tokenLimits[token]; ok && token != "" {
		return "token:" + token, limit
	}
	return "ip:" + ip, l.ipLimit
}
