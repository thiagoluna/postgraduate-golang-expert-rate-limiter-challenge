package limiter

import (
	"context"
	"time"
)

// StorageStrategy é a estratégia de persistência usada pelo RateLimiter.
// Para trocar o Redis por outro mecanismo basta criar uma nova implementação
// desta interface e injetá-la em NewRateLimiter.
type StorageStrategy interface {
	// Increment soma 1 ao contador da chave e retorna o valor atual.
	// Quando o contador é criado, ele deve expirar após window.
	Increment(ctx context.Context, key string, window time.Duration) (int, error)
	// Block bloqueia a chave pela duração informada.
	Block(ctx context.Context, key string, duration time.Duration) error
	// IsBlocked informa se a chave está bloqueada.
	IsBlocked(ctx context.Context, key string) (bool, error)
}
