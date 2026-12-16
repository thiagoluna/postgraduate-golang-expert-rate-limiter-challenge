package storage

import (
	"context"
	"sync"
	"time"
)

type counter struct {
	count     int
	expiresAt time.Time
}

// MemoryStorage guarda os dados em memória. Útil para testes e para
// demonstrar a troca de estratégia (não compartilha estado entre instâncias).
type MemoryStorage struct {
	mu       sync.Mutex
	counters map[string]*counter
	blocks   map[string]time.Time
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		counters: make(map[string]*counter),
		blocks:   make(map[string]time.Time),
	}
}

func (s *MemoryStorage) Increment(ctx context.Context, key string, window time.Duration) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	c, ok := s.counters[key]
	if !ok || now.After(c.expiresAt) {
		c = &counter{expiresAt: now.Add(window)}
		s.counters[key] = c
	}
	c.count++
	return c.count, nil
}

func (s *MemoryStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.blocks[key] = time.Now().Add(duration)
	return nil
}

func (s *MemoryStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	until, ok := s.blocks[key]
	if !ok {
		return false, nil
	}
	if time.Now().After(until) {
		delete(s.blocks, key)
		return false, nil
	}
	return true, nil
}
