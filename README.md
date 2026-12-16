# Rate Limiter em Go

Rate Limiter implementado como middleware HTTP, limitando requisições por **IP** ou por **Token de acesso** (header `API_KEY`), com persistência no **Redis**.

Quando o limite é excedido, o servidor responde:

- **Status:** `429 Too Many Requests`
- **Corpo:** `you have reached the maximum number of requests or actions allowed within a certain time frame`

E o IP/Token fica bloqueado pelo tempo configurado em `BLOCK_DURATION_SECONDS`.

## Como funciona

1. A cada requisição o middleware extrai o IP do cliente e o header `API_KEY`.
2. **Precedência (Token > IP):** se o token informado estiver configurado em `RATE_LIMIT_TOKENS`, vale o limite do token. Caso contrário (sem token ou token desconhecido), vale o limite por IP (`RATE_LIMIT_IP`).
3. Se a chave (IP ou token) estiver bloqueada, a requisição é rejeitada com 429.
4. Senão, o contador da chave é incrementado. O contador expira em 1 segundo (janela fixa de 1s = requisições por segundo).
5. Se o contador passar do limite, a chave é bloqueada por `BLOCK_DURATION_SECONDS` e a requisição é rejeitada com 429.

## Estrutura

```
cmd/server/main.go                         # sobe o servidor (chi) e injeta as dependências
configs/config.go                          # leitura de configuração (.env / variáveis de ambiente) com viper
internal/limiter/limiter.go                # regra de negócio do rate limiter (independente de HTTP e de Redis)
internal/limiter/storage.go                # interface StorageStrategy (padrão Strategy)
internal/infra/storage/redis.go            # estratégia Redis
internal/infra/storage/memory.go           # estratégia em memória (usada nos testes)
internal/infra/web/middleware/ratelimiter.go  # middleware HTTP
```

A lógica de negócio (`internal/limiter`) não conhece HTTP nem Redis: o middleware apenas extrai IP/token e chama `RateLimiter.Allow`, e a persistência é feita por uma `StorageStrategy`.

## Configuração

Todas as configurações são feitas via variáveis de ambiente ou pelo arquivo `.env` na raiz (variáveis de ambiente têm prioridade sobre o `.env`).

O `.env` não é versionado. Crie o seu a partir do exemplo:

```bash
cp .env.example .env
```

| Variável | Descrição | Padrão |
|---|---|---|
| `WEB_SERVER_PORT` | Porta do servidor web | `8080` |
| `STORAGE_STRATEGY` | Estratégia de persistência: `redis` ou `memory` | `redis` |
| `REDIS_ADDR` | Endereço do Redis | `localhost:6379` |
| `REDIS_PASSWORD` | Senha do Redis | vazio |
| `REDIS_DB` | Database do Redis | `0` |
| `RATE_LIMIT_IP` | Máximo de requisições por segundo por IP | `10` |
| `RATE_LIMIT_TOKENS` | Limites por token, formato `token:limite` separados por vírgula | vazio |
| `BLOCK_DURATION_SECONDS` | Tempo de bloqueio após exceder o limite | `300` |

Trecho do `.env.example`:

```env
RATE_LIMIT_IP=10
RATE_LIMIT_TOKENS=abc123:100,xyz789:5
BLOCK_DURATION_SECONDS=300
```

Com essa configuração: um IP pode fazer 10 req/s; o token `abc123` pode fazer 100 req/s; o token `xyz789` pode fazer 5 req/s. Excedeu, fica bloqueado por 5 minutos.

## Como alterar a estratégia de persistência

A persistência segue o padrão **Strategy** através da interface `StorageStrategy` (`internal/limiter/storage.go`):

```go
type StorageStrategy interface {
	Increment(ctx context.Context, key string, window time.Duration) (int, error)
	Block(ctx context.Context, key string, duration time.Duration) error
	IsBlocked(ctx context.Context, key string) (bool, error)
}
```

Já existem duas implementações: `RedisStorage` e `MemoryStorage`, selecionáveis por `STORAGE_STRATEGY`.

Para usar outro mecanismo (ex: Memcached, banco relacional):

1. Crie uma struct em `internal/infra/storage` que implemente os três métodos da interface.
2. Adicione um `case` na função `newStorage` em `cmd/server/main.go`.
3. Configure `STORAGE_STRATEGY` com o novo nome.

Nenhuma alteração é necessária no limiter ou no middleware.

## Como executar

Pré-requisito: Docker com Docker Compose.

```bash
cp .env.example .env
docker compose up --build
```

A aplicação sobe na porta **8080** junto com o Redis.

Testando:

```bash
# por IP (limite 10 req/s): a partir da 11ª requisição no mesmo segundo retorna 429
for i in $(seq 1 12); do curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/; done

# por token (limite 100 req/s): o token sobrepõe o limite do IP
for i in $(seq 1 12); do curl -s -o /dev/null -w "%{http_code}\n" -H "API_KEY: abc123" http://localhost:8080/; done
```

> Após o bloqueio, o IP/token só volta a ser aceito depois de `BLOCK_DURATION_SECONDS`. Para "resetar" durante os testes: `docker compose exec redis redis-cli FLUSHALL`.

## Testes automatizados

```bash
docker compose run --rm test
```

Roda `go test ./...` dentro de um container, com um Redis real. Os testes cobrem:

- `internal/limiter`: limite por IP, precedência do token sobre o IP (com limite maior e menor), token desconhecido usando o limite do IP, permanência do bloqueio e desbloqueio após o tempo configurado.
- `internal/infra/web/middleware`: status 429, mensagem exata e uso do header `API_KEY`.
- `internal/infra/storage`: integração da estratégia Redis (contador com expiração e bloqueio com TTL).

Para finalizar: `docker compose down`.
