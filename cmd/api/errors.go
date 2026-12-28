package main

import (
	"errors"
	"net/http"
	"runtime/debug"

	"github.com/Alazar12345/addis-eats-backend/internal/menu"
	"github.com/Alazar12345/addis-eats-backend/internal/order"
	"github.com/Alazar12345/addis-eats-backend/internal/validator"
)

func (app *application) writeError(w http.ResponseWriter, status int, msg string, fields map[string]string) {
	errObj := map[string]any{
		"message": msg,
	}
	if len(fields) > 0 {
		errObj["fields"] = fields
	}
	writeJSON(w, status, envelope{"error": errObj})
}

func (app *application) badRequest(w http.ResponseWriter, msg string) {
	app.writeError(w, http.StatusBadRequest, msg, nil)
}

func (app *application) invalidCredentials(w http.ResponseWriter) {
	app.writeError(w, http.StatusUnauthorized, "invalid authentication credentials", nil)
}

func (app *application) invalidToken(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	app.writeError(w, http.StatusUnauthorized, "invalid or missing authentication token", nil)
}

func (app *application) notFound(w http.ResponseWriter, msg string) {
	app.writeError(w, http.StatusNotFound, msg, nil)
}

func (app *application) conflict(w http.ResponseWriter, msg string) {
	app.writeError(w, http.StatusConflict, msg, nil)
}

func (app *application) failedValidation(w http.ResponseWriter, fields map[string]string) {
	app.writeError(w, http.StatusUnprocessableEntity, "the request was not valid", fields)
}

func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	loggerFrom(r).Error("server error",
		"err", err,
		"method", r.Method,
		"path", r.URL.Path,
		"trace", string(debug.Stack()),
	)
	app.writeError(w, http.StatusInternalServerError, "internal error", nil)
}

func (app *application) handleError(w http.ResponseWriter, r *http.Request, err error) {
	var valErr *validator.Error
	switch {
	case errors.As(err, &valErr):
		app.failedValidation(w, valErr.Fields)
	case errors.Is(err, menu.ErrNotFound):
		app.notFound(w, "dish not found")
	case errors.Is(err, order.ErrNotFound):
		app.notFound(w, "order not found")
	case errors.Is(err, order.ErrInvalidTransition):
		app.conflict(w, "invalid status transition")
	default:
		app.serverError(w, r, err)
	}
}

func (app *application) forbidden(w http.ResponseWriter) {
	writeError(w, http.StatusForbidden, "you do not have permission to access this resource")
}
