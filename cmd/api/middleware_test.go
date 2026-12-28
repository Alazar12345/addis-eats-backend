package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Alazar12345/addis-eats-backend/internal/order"
)

func newTestLogger(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level}))
}

func TestRecoverPanic(t *testing.T) {
	var logBuf bytes.Buffer
	app := &application{
		logger: newTestLogger(&logBuf, slog.LevelInfo),
	}

	boom := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("nil map write simulation")
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/dishes", nil)

	chain(boom, app.requestID, app.recoverPanic).ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want %d", rr.Code, http.StatusInternalServerError)
	}
	if got := rr.Header().Get("Connection"); got != "close" {
		t.Errorf("got Connection header %q, want %q", got, "close")
	}

	var entry map[string]any
	if err := json.Unmarshal(logBuf.Bytes(), &entry); err != nil {
		t.Fatalf("expected valid JSON log line, got %q: %v", logBuf.String(), err)
	}
	if entry["level"] != "ERROR" {
		t.Errorf("got level %v, want ERROR", entry["level"])
	}
	if entry["request_id"] == "" || entry["request_id"] == nil {
		t.Errorf("expected request_id in error log entry, got %v", entry)
	}
	if !strings.Contains(entry["err"].(string), "nil map write simulation") {
		t.Errorf("expected panic message in err field, got %v", entry["err"])
	}
}

func TestSecureHeaders(t *testing.T) {
	app := &application{
		logger: newTestLogger(io.Discard, slog.LevelInfo),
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
		logger: newTestLogger(io.Discard, slog.LevelInfo),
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

func TestRequestIDAndStructuredLogRequest(t *testing.T) {
	var logBuf bytes.Buffer
	app := &application{
		logger: newTestLogger(&logBuf, slog.LevelInfo),
	}

	createdHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"data":{"id":"1"}}`))
	})

	h := chain(createdHandler, app.requestID, app.logRequest)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/orders", nil)
	h.ServeHTTP(rr, req)

	reqID := rr.Header().Get("X-Request-Id")
	if reqID == "" {
		t.Fatal("expected generated X-Request-Id response header")
	}

	var entry map[string]any
	if err := json.Unmarshal(logBuf.Bytes(), &entry); err != nil {
		t.Fatalf("expected valid JSON log line, got %q: %v", logBuf.String(), err)
	}
	if entry["msg"] != "request completed" {
		t.Errorf("got msg %v, want %q", entry["msg"], "request completed")
	}
	if entry["method"] != "POST" || entry["path"] != "/v1/orders" {
		t.Errorf("unexpected method/path: %v", entry)
	}
	if int(entry["status"].(float64)) != http.StatusCreated {
		t.Errorf("got status %v, want 201", entry["status"])
	}
	if entry["request_id"] != reqID {
		t.Errorf("got request_id %v, want %q", entry["request_id"], reqID)
	}
	if int(entry["bytes"].(float64)) == 0 {
		t.Errorf("expected non-zero bytes count, got %v", entry["bytes"])
	}
}

func TestHealthSkipsInfoLogging(t *testing.T) {
	var logBuf bytes.Buffer
	app := &application{
		logger: newTestLogger(&logBuf, slog.LevelInfo),
	}

	h := chain(http.HandlerFunc(app.health), app.requestID, app.logRequest)
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	h.ServeHTTP(rr, req)

	if logBuf.Len() != 0 {
		t.Errorf("expected /health not to emit Info logs, got %q", logBuf.String())
	}
}

func TestPhoneRedactionInLogs(t *testing.T) {
	var logBuf bytes.Buffer
	logger := newTestLogger(&logBuf, slog.LevelInfo)

	o := order.Order{
		ID:           "ord_1",
		Phone:        order.Phone("0911223344"),
		DeliveryArea: "Bole",
		TotalSantim:  24000,
	}

	logger.Info("order inspected", "order", o)

	out := logBuf.String()
	if strings.Contains(out, "0911223344") {
		t.Fatalf("full phone number leaked into log output: %s", out)
	}
	if !strings.Contains(out, "****44") {
		t.Fatalf("expected masked phone ****44 in log output: %s", out)
	}
}
