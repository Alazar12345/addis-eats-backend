package main

import (
	"net/http"
	"time"

	_ "github.com/Alazar12345/addis-eats-backend/docs"
	"github.com/Alazar12345/addis-eats-backend/internal/user"
	httpSwagger "github.com/swaggo/http-swagger"
	"golang.org/x/time/rate"
)

// Middleware execution order (outermost -> innermost):
//  1. requestID     - Attaches a sanitized or generated X-Request-Id to the response and context before logging or error responses run.
//  2. recoverPanic  - Catches any panic inside lower middleware or handlers and returns a 500 rather than crashing the process.
//  3. logRequest    - Records method, path, captured status code, duration, and request ID for every request (including 429s and CORS preflights).
//  4. rateLimit     - Enforces a per-client token bucket (2 req/s, burst 4) and returns 429 with Retry-After when exceeded.
//  5. secureHeaders - Sets X-Content-Type-Options, X-Frame-Options, and Referrer-Policy before any response headers are flushed.
//  6. enableCORS    - Validates Origin against the configured whitelist and short-circuits OPTIONS preflights with 204 before routing.
//  7. recordMetrics - Tracks per-route request counts and total duration in a mutex-guarded map.
//  8. timeout       - Bounds request context lifetime to 5 seconds before invoking the matched handler.
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	globalLimiter := newRateLimiterStore(rate.Limit(2), 4, 3*time.Minute)
	loginLimiter := newRateLimiterStore(rate.Every(12*time.Second), 5, 10*time.Minute)

	authed := func(h http.HandlerFunc) http.Handler {
		return app.requireAuth(http.HandlerFunc(h))
	}
	role := func(h http.HandlerFunc, rs ...user.Role) http.Handler {
		return app.requireAuth(app.requireRole(rs...)(http.HandlerFunc(h)))
	}

	// Public routes
	mux.HandleFunc("GET /health", app.health)
	mux.HandleFunc("GET /v1/metrics", app.showMetrics)
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)
	mux.HandleFunc("GET /v1/dishes", app.listDishes)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)
	mux.HandleFunc("GET /v1/dishes/{id}/image", app.showDishImage)
	mux.Handle("POST /v1/dishes/{id}/image", role(app.uploadDishImage, user.RoleRestaurant))

	// Auth routes (stricter 5/min limiter on login)
	mux.Handle("POST /v1/auth/login", app.rateLimit(loginLimiter, 5, 12)(http.HandlerFunc(app.login)))
	mux.HandleFunc("POST /v1/auth/refresh", app.refresh)
	mux.Handle("POST /v1/auth/logout", authed(app.logout))

	// Orders (role-gated on routes, ownership-checked inside handlers)
	mux.Handle("POST /v1/orders", role(app.createOrder, user.RoleCustomer))
	mux.Handle("GET /v1/orders", authed(app.listOrders))
	mux.Handle("GET /v1/orders/{id}", authed(app.showOrder))
	mux.Handle("PATCH /v1/orders/{id}", authed(app.updateOrder))
	mux.Handle("POST /v1/stream/ticket", authed(app.issueStreamTicket))
	mux.HandleFunc("GET /v1/orders/{id}/stream", app.orderStream)
	mux.Handle("POST /v1/complaints", authed(app.createComplaint))

	return chain(
		mux,
		app.requestID,
		app.recoverPanic,
		app.logRequest,
		app.rateLimit(globalLimiter, 2, 1),
		app.secureHeaders,
		app.enableCORS,
		app.recordMetrics,
		app.timeout(5*time.Second),
	)
}
