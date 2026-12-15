package main

import (
	"errors"
	"net/http"

	"github.com/Alazar12345/addis-eats-backend/internal/menu"
	"github.com/Alazar12345/addis-eats-backend/internal/order"
	"github.com/Alazar12345/addis-eats-backend/internal/validator"
)

func (app *application) failedValidation(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusUnprocessableEntity, envelope{
		"error": map[string]any{
			"message": "the request was not valid",
			"fields":  fields,
		},
	})
}

func (app *application) handleError(w http.ResponseWriter, err error) {
	var vErr *validator.Error
	switch {
	case errors.As(err, &vErr):
		app.failedValidation(w, vErr.Fields)
	case errors.Is(err, menu.ErrNotFound), errors.Is(err, order.ErrNotFound):
		app.notFound(w, "resource not found")
	case errors.Is(err, order.ErrInvalidTransition):
		app.conflict(w, "that transition is not allowed")
	default:
		app.serverError(w, err)
	}
}

func (app *application) notFoundRoute(w http.ResponseWriter, r *http.Request) {
	app.notFound(w, "the requested resource was not found")
}

func (app *application) notFound(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusNotFound, msg)
}

func (app *application) badRequest(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusBadRequest, msg)
}

func (app *application) conflict(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusConflict, msg)
}

func (app *application) serverError(w http.ResponseWriter, err error) {
	app.logger.Println(err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}