package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	// system
	mux.HandleFunc("GET /health", app.health)

	// dishes (v1)
	mux.HandleFunc("GET /v1/dishes", app.listDishes)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)

	// orders (v1)
	mux.HandleFunc("GET /v1/orders", app.listOrders)
	mux.HandleFunc("POST /v1/orders", app.createOrder)
	mux.HandleFunc("GET /v1/orders/{id}", app.showOrder)
	mux.HandleFunc("PATCH /v1/orders/{id}", app.updateOrder)

	// catch-all 404
	mux.HandleFunc("/", app.notFoundRoute)

	return mux
}