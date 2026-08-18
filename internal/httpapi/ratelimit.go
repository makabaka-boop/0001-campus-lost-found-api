package httpapi

import (
	"net/http"
	"sync"
	"time"
)

// tokenBucket is a simple in-memory rate limiter keyed by client identity.
type tokenBucket struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	rate     int           // tokens replenished per window
	capacity int           // burst size
	window   time.Duration // replenishment period
}

type bucket struct {
	tokens   float64
	lastSeen time.Time
}

// newTokenBucket builds a limiter with the given rate and burst capacity.
func newTokenBucket(rate, capacity int, window time.Duration) *tokenBucket {
	return &tokenBucket{
		buckets:  make(map[string]*bucket),
		rate:     rate,
		capacity: capacity,
		window:   window,
	}
}

// allow reports whether a request from key may proceed and updates state.
func (t *tokenBucket) allow(key string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()
	b, ok := t.buckets[key]
	if !ok {
		t.buckets[key] = &bucket{tokens: float64(t.capacity) - 1, lastSeen: now}
		return true
	}
	elapsed := now.Sub(b.lastSeen).Seconds()
	refill := elapsed * (float64(t.rate) / t.window.Seconds())
	b.tokens += refill
	if b.tokens > float64(t.capacity) {
		b.tokens = float64(t.capacity)
	}
	b.lastSeen = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// rateLimitMiddleware wraps next with a per-client token bucket. Client identity
// is derived from X-User-Id (falling back to remote address) so anonymous
// bursts share a single budget.
func rateLimitMiddleware(next http.Handler) http.Handler {
	limiter := newTokenBucket(30, 60, time.Minute)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-User-Id")
		if key == "" {
			key = r.RemoteAddr
		}
		if !limiter.allow(key) {
			writeJSON(w, http.StatusTooManyRequests, map[string]any{
				"code":    "RATE_LIMITED",
				"message": "too many requests, slow down",
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}
