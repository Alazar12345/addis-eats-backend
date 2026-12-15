package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Alazar12345/addis-eats-backend/internal/order"
	"github.com/Alazar12345/addis-eats-backend/internal/validator"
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

	in.Normalize()
	v := validator.New()
	in.Validate(v)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	created, err := app.orders.Create(in, app.dishes)
	if err != nil {
		app.handleError(w, err)
		return
	}

	w.Header().Set("Location", "/v1/orders/"+created.ID)
	writeJSON(w, http.StatusCreated, envelope{"data": created})
}

func (app *application) showOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "order not found")
		return
	}

	o, err := app.orders.ByID(id)
	if err != nil {
		app.handleError(w, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": o})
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

	v := validator.New()
	in.Validate(v)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	nextStatus, _ := order.ParseStatus(strings.TrimSpace(*in.Status))
	updated, err := app.orders.UpdateStatus(id, nextStatus)
	if err != nil {
		app.handleError(w, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": updated})
}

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
		app.handleError(w, err)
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