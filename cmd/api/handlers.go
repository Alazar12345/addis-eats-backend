package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Alazar12345/addis-eats-backend/internal/menu"
	"github.com/Alazar12345/addis-eats-backend/internal/order"
)

func (app *application) health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (app *application) listDishes(w http.ResponseWriter, r *http.Request) {
	dishes, err := app.dishes.All()
	if err != nil {
		app.logger.Println(err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, dishes)
}

func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	dish, err := app.dishes.ByID(id)

	switch {
	case errors.Is(err, menu.ErrNotFound):
		writeError(w, http.StatusNotFound, "dish not found")

	case err != nil:
		app.logger.Println(err)
		writeError(w, http.StatusInternalServerError, "internal error")

	default:
		writeJSON(w, http.StatusOK, dish)
	}
}

func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in order.CreateOrderRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "malformed JSON body")
		return
	}

	if len(in.DishIDs) == 0 {
		writeError(w, http.StatusBadRequest, "dish_ids must not be empty")
		return
	}

	items := []order.OrderItem{}
	total := 0

	for _, id := range in.DishIDs {
		dish, err := app.dishes.ByID(id)

		if errors.Is(err, menu.ErrNotFound) {
			writeError(w, http.StatusNotFound, "dish not found")
			return
		}

		if err != nil {
			app.logger.Println(err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}

		item := order.OrderItem{
			DishID:      dish.ID,
			Name:        dish.Name,
			PriceSantim: dish.PriceSantim,
			Quantity:    1,
			LineTotal:   dish.PriceSantim,
		}

		items = append(items, item)
		total += item.LineTotal
	}

	o := order.Order{
		Items:        items,
		TotalSantim:  total,
		DeliveryArea: in.DeliveryArea,
	}

	created, err := app.orders.Create(o)

	if err != nil {
		app.logger.Println(err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.Header().Set("Location", "/orders/"+created.ID)

	writeJSON(w, http.StatusCreated, created)
}

func (app *application) listOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := app.orders.All()

	if err != nil {
		app.logger.Println(err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, orders)
}
