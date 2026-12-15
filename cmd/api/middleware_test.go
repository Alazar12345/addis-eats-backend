package main

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecoverPanic(t *testing.T) {
	var logBuf bytes.Buffer
	app := &application{
		logger: log.New(&logBuf, "", 0),
	}

	boom := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("nil map write simulation")
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/dishes", nil)

	app.recoverPanic(boom).ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want %d", rr.Code, http.StatusInternalServerError)
	}
	if got := rr.Header().Get("Connection"); got != "close" {
		t.Errorf("got Connection header %q, want %q", got, "close")
	}
	if !strings.Contains(logBuf.String(), "panic: nil map write simulation") {
		t.Errorf("expected panic message in log output, got %q", logBuf.String())
	}
}

func TestSecureHeaders(t *testing.T) {
	app := &application{
		logger: log.New(io.Discard, "", 0),
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/dishes", nil)

	app.secureHeaders(next).ServeHTTP(rr, req)

	if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("got X-Content-Type-Options %q, want %q", got, "nosniff")
	}
	if got := rr.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("got X-Frame-Options %q, want %q", got, "DENY")
	}
	if got := rr.Header().Get("Referrer-Policy"); got != "no-referrer" {
		t.Errorf("got Referrer-Policy %q, want %q", got, "no-referrer")
	}
}

func TestEnableCORS(t *testing.T) {
	app := &application{
		config: config{
			origins: []string{"http://localhost:3000", "https://addiseats.et"},
		},
		logger: log.New(io.Discard, "", 0),
	}

	handlerCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		w.WriteHeader(http.StatusOK)
	})

	t.Run("allowed origin simple GET", func(t *testing.T) {
		handlerCalled = false
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/v1/dishes", nil)
		req.Header.Set("Origin", "http://localhost:3000")

		app.enableCORS(next).ServeHTTP(rr, req)

		if !handlerCalled {
			t.Fatal("expected next handler to be called for GET")
		}
		if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
			t.Errorf("got Allow-Origin %q, want %q", got, "http://localhost:3000")
		}
		if got := rr.Header().Get("Vary"); got != "Origin" {
			t.Errorf("got Vary %q, want %q", got, "Origin")
		}
	})

	t.Run("disallowed origin omitted", func(t *testing.T) {
		handlerCalled = false
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/v1/dishes", nil)
		req.Header.Set("Origin", "https://evil.example.com")

		app.enableCORS(next).ServeHTTP(rr, req)

		if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("expected no Access-Control-Allow-Origin header, got %q", got)
		}
	})

	t.Run("allowed origin OPTIONS preflight short-circuits with 204", func(t *testing.T) {
		handlerCalled = false
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/v1/orders", nil)
		req.Header.Set("Origin", "https://addiseats.et")
		req.Header.Set("Access-Control-Request-Method", "POST")
		req.Header.Set("Access-Control-Request-Headers", "Content-Type")

		app.enableCORS(next).ServeHTTP(rr, req)

		if handlerCalled {
			t.Fatal("expected preflight OPTIONS to short-circuit without calling next handler")
		}
		if rr.Code != http.StatusNoContent {
			t.Fatalf("got status %d, want %d", rr.Code, http.StatusNoContent)
		}
		if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "https://addiseats.et" {
			t.Errorf("got Allow-Origin %q, want %q", got, "https://addiseats.et")
		}
		if got := rr.Header().Get("Access-Control-Allow-Methods"); got == "" {
			t.Error("expected Access-Control-Allow-Methods header on preflight")
		}
		if got := rr.Header().Get("Access-Control-Allow-Headers"); got == "" {
			t.Error("expected Access-Control-Allow-Headers header on preflight")
		}
	})
}

func TestRequestIDAndLogRequest(t *testing.T) {
	var logBuf bytes.Buffer
	app := &application{
		logger: log.New(&logBuf, "", 0),
	}

	createdHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	h := chain(createdHandler, app.requestID, app.logRequest)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/orders", nil)
	h.ServeHTTP(rr, req)

	reqID := rr.Header().Get("X-Request-Id")
	if reqID == "" {
		t.Fatal("expected generated X-Request-Id response header")
	}

	logLine := logBuf.String()
	if !strings.Contains(logLine, "POST /v1/orders 201") {
		t.Errorf("expected method, path, and status 201 in log, got %q", logLine)
	}
	if !strings.Contains(logLine, reqID) {
		t.Errorf("expected request ID %q in log line %q", reqID, logLine)
	}
}