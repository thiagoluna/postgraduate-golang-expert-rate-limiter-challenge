package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/thiagoluna/postgraduate-golang-expert-rate-limiter-challenge/internal/infra/storage"
	"github.com/thiagoluna/postgraduate-golang-expert-rate-limiter-challenge/internal/limiter"
)

func newHandler(ipLimit int, tokens map[string]int) http.Handler {
	l := limiter.NewRateLimiter(storage.NewMemoryStorage(), ipLimit, tokens, time.Minute)
	return RateLimiter(l)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}))
}

func doRequest(h http.Handler, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "192.168.0.1:12345"
	if token != "" {
		req.Header.Set(TokenHeader, token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestMiddlewareBlocksByIP(t *testing.T) {
	h := newHandler(3, nil)

	for i := 0; i < 3; i++ {
		rec := doRequest(h, "")
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "ok", rec.Body.String())
	}

	rec := doRequest(h, "")
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, RateLimitExceeded, rec.Body.String())
}

func TestMiddlewareTokenHeaderOverridesIP(t *testing.T) {
	h := newHandler(3, map[string]int{"abc123": 6})

	for i := 0; i < 6; i++ {
		rec := doRequest(h, "abc123")
		assert.Equal(t, http.StatusOK, rec.Code, "request %d with token should pass", i+1)
	}

	rec := doRequest(h, "abc123")
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t, RateLimitExceeded, rec.Body.String())
}
