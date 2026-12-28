package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Alazar12345/addis-eats-backend/internal/order"
	"github.com/Alazar12345/addis-eats-backend/internal/validator"
)

// createOrder godoc
// @Summary      Place a new order
// @Description  Validates TeleBirr phone number, served delivery area, and 1..50 dish line items (quantity 1..20) and creates a new order.
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        request  body      order.CreateOrderRequest  true  "Order creation payload"
// @Success      201      {object}  OrderResponse
// @Failure      400      {object}  ErrorResponse
// @Failure      422      {object}  ErrorResponse
// @Failure      500      {object}  ErrorResponse
// @Router       /v1/orders [post]
func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in order.CreateOrderRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	in.Normalize()
	v := validator.New()
	in.Validate(v)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	created, err := app.orders.Create(in, app.dishes)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Location", "/v1/orders/"+created.ID)
	writeJSON(w, http.StatusCreated, envelope{"data": created})
}

// showOrder godoc
// @Summary      Get an order by ID
// @Description  Returns a single order by its identifier with Cache-Control: no-store.
// @Tags         orders
// @Produce      json
// @Param        id   path      string  true  "Order ID"
// @Success      200  {object}  OrderResponse
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /v1/orders/{id} [get]
func (app *application) showOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "order not found")
		return
	}

	o, err := app.orders.ByID(id)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": o})
}

// updateOrder godoc
// @Summary      Update order status
// @Description  Transitions an order along the allowed state machine: placed -> accepted -> cooking -> on_the_way -> delivered.
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        id       path      string                    true  "Order ID"
// @Param        request  body      order.UpdateOrderRequest  true  "Next status payload"
// @Success      200      {object}  OrderResponse
// @Failure      400      {object}  ErrorResponse
// @Failure      404      {object}  ErrorResponse
// @Failure      409      {object}  ErrorResponse
// @Failure      422      {object}  ErrorResponse
// @Failure      500      {object}  ErrorResponse
// @Router       /v1/orders/{id} [patch]
func (app *application) updateOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "order not found")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)
	var in order.UpdateOrderRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	v := validator.New()
	in.Validate(v)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	nextStatus, _ := order.ParseStatus(strings.TrimSpace(*in.Status))
	updated, err := app.orders.UpdateStatus(id, nextStatus)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": updated})
}

// listOrders godoc
// @Summary      List orders
// @Description  Returns orders optionally filtered by status and served delivery area.
// @Tags         orders
// @Produce      json
// @Param        status  query     string  false  "Order status (placed, accepted, cooking, on_the_way, delivered)"
// @Param        area    query     string  false  "Delivery area (Bole, Kazanchis, Piazza, CMC, Sarbet, Megenagna)"
// @Success      200     {object}  OrderListResponse
// @Failure      422     {object}  ErrorResponse
// @Failure      500     {object}  ErrorResponse
// @Router       /v1/orders [get]
func (app *application) listOrders(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	v := validator.New()
	filters := map[string]any{}
	var q order.Query

	if qs.Has("status") {
		rawStatus := readString(qs, "status", "")
		parsed, ok := order.ParseStatus(rawStatus)
		v.Check(ok, "status", "must be a valid order status")
		if ok {
			q.Status = &parsed
			filters["status"] = rawStatus
		}
	}

	if qs.Has("area") {
		area := readString(qs, "area", "")
		v.Check(order.ValidArea(area), "area", "must be a served delivery area")
		if order.ValidArea(area) {
			q.Area = area
			filters["area"] = area
		}
	}

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	orders, err := app.orders.Filter(q)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{
		"data": orders,
		"meta": map[string]any{
			"count":   len(orders),
			"filters": filters,
		},
	})
}
