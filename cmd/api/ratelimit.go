package main

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type clientLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type rateLimiterStore struct {
	mu      sync.Mutex
	clients map[string]*clientLimiter
	r       rate.Limit
	burst   int
	ttl     time.Duration
}

func newRateLimiterStore(r rate.Limit, burst int, ttl time.Duration) *rateLimiterStore {
	s := &rateLimiterStore{
		clients: make(map[string]*clientLimiter),
		r:       r,
		burst:   burst,
		ttl:     ttl,
	}
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			s.evict(time.Now())
		}
	}()
	return s
}

func (s *rateLimiterStore) evict(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, c := range s.clients {
		if now.Sub(c.lastSeen) > s.ttl {
			delete(s.clients, k)
		}
	}
}

func (s *rateLimiterStore) allow(key string) bool {
	s.mu.Lock()
	c, ok := s.clients[key]
	if !ok {
		c = &clientLimiter{limiter: rate.NewLimiter(s.r, s.burst)}
		s.clients[key] = c
	}
	c.lastSeen = time.Now()
	allowed := c.limiter.Allow()
	s.mu.Unlock()
	return allowed
}

func clientKey(r *http.Request) string {
	if claims, ok := claimsFrom(r); ok && claims.Subject != "" {
		return "user:" + claims.Subject
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "ip:" + r.RemoteAddr
	}
	return "ip:" + host
}

func (app *application) rateLimit(store *rateLimiterStore, limitHeader int, retryAfterSec int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := clientKey(r)
			if !store.allow(key) {
				loggerFrom(r).Warn("rate limit exceeded", "client_key", key, "path", r.URL.Path)
				w.Header().Set("Retry-After", strconv.Itoa(retryAfterSec))
				w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limitHeader))
				w.Header().Set("X-RateLimit-Remaining", "0")
				writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
