package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/redis/go-redis/v9"
	"github.com/thiagoluna/postgraduate-golang-expert-rate-limiter-challenge/configs"
	"github.com/thiagoluna/postgraduate-golang-expert-rate-limiter-challenge/internal/infra/storage"
	ratelimiter "github.com/thiagoluna/postgraduate-golang-expert-rate-limiter-challenge/internal/infra/web/middleware"
	"github.com/thiagoluna/postgraduate-golang-expert-rate-limiter-challenge/internal/limiter"
)

func main() {
	cfg, err := configs.LoadConfig(".")
	if err != nil {
		panic(err)
	}
	tokenLimits, err := configs.ParseTokenLimits(cfg.TokenLimits)
	if err != nil {
		panic(err)
	}

	rateLimiter := limiter.NewRateLimiter(
		newStorage(cfg.StorageStrategy, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB),
		cfg.RateLimitIP,
		tokenLimits,
		time.Duration(cfg.BlockDurationSeconds)*time.Second,
	)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(ratelimiter.RateLimiter(rateLimiter))
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	log.Printf("servidor iniciado na porta %s (storage: %s)", cfg.WebServerPort, cfg.StorageStrategy)
	if err := http.ListenAndServe(":"+cfg.WebServerPort, r); err != nil {
		log.Fatal(err)
	}
}

// newStorage escolhe a estratégia de persistência configurada em STORAGE_STRATEGY.
func newStorage(strategy, redisAddr, redisPassword string, redisDB int) limiter.StorageStrategy {
	switch strategy {
	case "memory":
		return storage.NewMemoryStorage()
	case "redis":
		client := redis.NewClient(&redis.Options{
			Addr:     redisAddr,
			Password: redisPassword,
			DB:       redisDB,
		})
		if err := client.Ping(context.Background()).Err(); err != nil {
			panic(err)
		}
		return storage.NewRedisStorage(client)
	default:
		panic("STORAGE_STRATEGY inválida: " + strategy)
	}
}
