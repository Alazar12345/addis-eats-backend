package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

func TestRateLimitAndHeaders(t *testing.T) {
	app := &application{}
	store := newRateLimiterStore(rate.Limit(2), 4, 3*time.Minute)
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	wrapped := app.rateLimit(store, 2, 1)(okHandler)

	// Burst of 4 should pass
	for i := 0; i < 4; i++ {
		req := httptest.NewRequest(http.MethodGet, "/v1/dishes", nil)
		req.RemoteAddr = "127.0.0.1:12345"
		rr := httptest.NewRecorder()
		wrapped.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("request %d: got %d, want 200", i+1, rr.Code)
		}
	}

	// 5th immediate request should return 429 with Retry-After and limit headers
	req := httptest.NewRequest(http.MethodGet, "/v1/dishes", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	rr := httptest.NewRecorder()
	wrapped.ServeHTTP(rr, req)

	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("5th request: got %d, want 429", rr.Code)
	}
	if rr.Header().Get("Retry-After") != "1" {
		t.Errorf("got Retry-After=%q, want %q", rr.Header().Get("Retry-After"), "1")
	}
	if rr.Header().Get("X-RateLimit-Limit") != "2" {
		t.Errorf("got X-RateLimit-Limit=%q, want %q", rr.Header().Get("X-RateLimit-Limit"), "2")
	}
	if rr.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Errorf("got X-RateLimit-Remaining=%q, want %q", rr.Header().Get("X-RateLimit-Remaining"), "0")
	}
}

func TestRateLimiterEviction(t *testing.T) {
	store := newRateLimiterStore(rate.Limit(2), 4, 10*time.Millisecond)
	store.allow("ip:10.0.0.1")

	time.Sleep(25 * time.Millisecond)
	store.evict(time.Now())

	store.mu.Lock()
	_, exists := store.clients["ip:10.0.0.1"]
	store.mu.Unlock()
	if exists {
		t.Fatal("expected idle client to be evicted")
	}
}
