package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Alazar12345/addis-eats-backend/internal/order"
)

func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in order.CreateOrderRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	created, err := app.orders.Create(in, app.dishes)
	switch {
	case errors.Is(err, order.ErrEmptyDishes):
		app.badRequest(w, "dish_ids must not be empty")
	case errors.Is(err, order.ErrDishNotFound):
		app.notFound(w, "dish not found")
	case err != nil:
		app.serverError(w, err)
	default:
		w.Header().Set("Location", "/v1/orders/"+created.ID)
		writeJSON(w, http.StatusCreated, envelope{"data": created})
	}
}

func (app *application) showOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "order not found")
		return
	}

	o, err := app.orders.ByID(id)
	switch {
	case errors.Is(err, order.ErrNotFound):
		app.notFound(w, "order not found")
	case err != nil:
		app.serverError(w, err)
	default:
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, envelope{"data": o})
	}
}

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
	if in.Status == nil {
		app.badRequest(w, "status is required")
		return
	}

	nextStatus, ok := order.ParseStatus(*in.Status)
	if !ok {
		app.badRequest(w, "invalid status: "+*in.Status)
		return
	}

	updated, err := app.orders.UpdateStatus(id, nextStatus)
	switch {
	case errors.Is(err, order.ErrNotFound):
		app.notFound(w, "order not found")
	case errors.Is(err, order.ErrInvalidTransition):
		app.conflict(w, "cannot transition order to "+*in.Status)
	case err != nil:
		app.serverError(w, err)
	default:
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, envelope{"data": updated})
	}
}

func (app *application) listOrders(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	filters := map[string]any{}
	var q order.Query

	if qs.Has("status") {
		rawStatus := readString(qs, "status", "")
		parsed, ok := order.ParseStatus(rawStatus)
		if !ok {
			app.badRequest(w, "invalid status: "+rawStatus)
			return
		}
		q.Status = &parsed
		filters["status"] = rawStatus
	}

	if qs.Has("area") {
		area := readString(qs, "area", "")
		if !order.ValidArea(area) {
			app.badRequest(w, "unknown delivery area: "+area)
			return
		}
		q.Area = area
		filters["area"] = area
	}

	orders, err := app.orders.Filter(q)
	if err != nil {
		app.serverError(w, err)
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