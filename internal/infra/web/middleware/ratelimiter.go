package middleware

import (
	"log"
	"net"
	"net/http"

	"github.com/thiagoluna/postgraduate-golang-expert-rate-limiter-challenge/internal/limiter"
)

const (
	TokenHeader       = "API_KEY"
	RateLimitExceeded = "you have reached the maximum number of requests or actions allowed within a certain time frame"
)

func RateLimiter(l *limiter.RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowed, err := l.Allow(r.Context(), clientIP(r), r.Header.Get(TokenHeader))
			if err != nil {
				log.Printf("rate limiter error: %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			if !allowed {
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(RateLimitExceeded))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
