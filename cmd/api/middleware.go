package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"github.com/Alazar12345/addis-eats-backend/internal/auth"
	"github.com/Alazar12345/addis-eats-backend/internal/user"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

type middleware func(http.Handler) http.Handler

func chain(h http.Handler, m ...middleware) http.Handler {
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}

type contextKey string

const (
	requestIDKey contextKey = "requestID"
	loggerKey    contextKey = "logger"
)

var validRequestIDRx = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func newRequestID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func requestIDFrom(r *http.Request) string {
	id, ok := r.Context().Value(requestIDKey).(string)
	if !ok || id == "" {
		return "unknown"
	}
	return id
}

func loggerFrom(r *http.Request) *slog.Logger {
	if l, ok := r.Context().Value(loggerKey).(*slog.Logger); ok && l != nil {
		return l
	}
	return slog.Default()
}

func (app *application) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				w.Header().Set("Connection", "close")
				app.serverError(w, r, fmt.Errorf("panic: %v", rec))
			}
		}()

		next.ServeHTTP(w, r)
	})
}

func (app *application) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if !validRequestIDRx.MatchString(id) {
			id = newRequestID()
		}

		w.Header().Set("X-Request-Id", id)

		base := app.logger
		if base == nil {
			base = slog.Default()
		}
		reqLogger := base.With("request_id", id)

		ctx := context.WithValue(r.Context(), requestIDKey, id)
		ctx = context.WithValue(ctx, loggerKey, reqLogger)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status  int
	written int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	n, err := w.ResponseWriter.Write(b)
	w.written += n
	return n, err
}

func (app *application) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(sw, r)

		durationMs := time.Since(start).Milliseconds()
		log := loggerFrom(r)

		if r.URL.Path == "/health" {
			log.Debug("request completed",
				"method", r.Method,
				"path", r.URL.Path,
				"status", sw.status,
				"duration_ms", durationMs,
				"bytes", sw.written,
			)
			return
		}

		log.Info("request completed",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration_ms", durationMs,
			"bytes", sw.written,
		)
	})
}

func (app *application) secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")

		next.ServeHTTP(w, r)
	})
}

func (app *application) enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")

		origin := r.Header.Get("Origin")
		if origin != "" && slices.Contains(app.config.origins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)

			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				w.Header().Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

func (app *application) timeout(d time.Duration) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), d)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type routeMetric struct {
	Count           int64 `json:"count"`
	TotalDurationMs int64 `json:"total_duration_ms"`
}

type metricsCollector struct {
	mu     sync.Mutex
	routes map[string]routeMetric
}

func newMetricsCollector() *metricsCollector {
	return &metricsCollector{
		routes: make(map[string]routeMetric),
	}
}

func (app *application) recordMetrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		elapsedMs := time.Since(start).Milliseconds()

		key := r.Method + " " + r.URL.Path
		app.metrics.mu.Lock()
		m := app.metrics.routes[key]
		m.Count++
		m.TotalDurationMs += elapsedMs
		app.metrics.routes[key] = m
		app.metrics.mu.Unlock()
	})
}

func (app *application) showMetrics(w http.ResponseWriter, r *http.Request) {
	app.metrics.mu.Lock()
	snapshot := make(map[string]routeMetric, len(app.metrics.routes))
	for k, v := range app.metrics.routes {
		snapshot[k] = v
	}
	app.metrics.mu.Unlock()

	writeJSON(w, http.StatusOK, envelope{"data": snapshot})
}

const userKey contextKey = "user"

func claimsFrom(r *http.Request) (auth.Claims, bool) {
	c, ok := r.Context().Value(userKey).(auth.Claims)
	return c, ok
}

func (app *application) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Authorization")

		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || strings.TrimSpace(raw) == "" {
			app.invalidToken(w)
			return
		}

		claims, err := app.auth.Verify(strings.TrimSpace(raw))
		if err != nil {
			app.invalidToken(w)
			return
		}

		reqLogger := loggerFrom(r).With("user_id", claims.Subject)
		ctx := context.WithValue(r.Context(), userKey, claims)
		ctx = context.WithValue(ctx, loggerKey, reqLogger)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (app *application) requireRole(roles ...user.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := claimsFrom(r)
			if !ok || !slices.Contains(roles, claims.Role) {
				app.forbidden(w)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
