package main

import (
	"net/http"
	"time"

	_ "github.com/Alazar12345/addis-eats-backend/docs"
	"github.com/Alazar12345/addis-eats-backend/internal/user"
	httpSwagger "github.com/swaggo/http-swagger"
)

// Middleware execution order (outermost -> innermost):
//  1. recoverPanic  - Must be outermost so any panic inside lower middleware or handlers becomes a 500 rather than crashing the process.
//  2. requestID     - Attaches a sanitized or generated X-Request-Id to the response and context before logging or error responses run.
//  3. logRequest    - Records method, path, captured status code, duration, and request ID for every request (including CORS preflights).
//  4. secureHeaders - Sets X-Content-Type-Options, X-Frame-Options, and Referrer-Policy before any response headers are flushed.
//  5. enableCORS    - Validates Origin against the configured whitelist and short-circuits OPTIONS preflights with 204 before routing.
//  6. recordMetrics - Tracks per-route request counts and total duration in a mutex-guarded map.
//  7. timeout       - Bounds request context lifetime to 5 seconds before invoking the matched handler.
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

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

	// Auth routes
	mux.HandleFunc("POST /v1/auth/login", app.login)
	mux.HandleFunc("POST /v1/auth/refresh", app.refresh)
	mux.Handle("POST /v1/auth/logout", authed(app.logout))

	// Orders (role-gated on routes, ownership-checked inside handlers)
	mux.Handle("POST /v1/orders", role(app.createOrder, user.RoleCustomer))
	mux.Handle("GET /v1/orders", authed(app.listOrders))
	mux.Handle("GET /v1/orders/{id}", authed(app.showOrder))
	mux.Handle("PATCH /v1/orders/{id}", authed(app.updateOrder))

	return chain(
		mux,
		app.requestID,
		app.recoverPanic,
		app.logRequest,
		app.secureHeaders,
		app.enableCORS,
		app.recordMetrics,
		app.timeout(5*time.Second),
	)
}