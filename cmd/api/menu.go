package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"

	"github.com/Alazar12345/addis-eats-backend/internal/menu"
)

func (app *application) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, envelope{"data": map[string]string{"status": "ok"}})
}

func (app *application) listDishes(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()

	var fastingPtr *bool
	filters := map[string]any{}

	if qs.Has("fasting") {
		fasting, ok := readBool(qs, "fasting")
		if !ok {
			app.badRequest(w, "fasting must be true or false")
			return
		}
		fastingPtr = &fasting
		filters["fasting"] = fasting
	}

	sort := readString(qs, "sort", "name")
	if !menu.ValidSort(sort) {
		app.badRequest(w, "unknown sort: "+sort)
		return
	}

	limit, err := readInt(qs, "limit", 20)
	if err != nil || limit < 1 {
		app.badRequest(w, "limit must be a positive number")
		return
	}
	limit = min(limit, 100)

	q := menu.Query{Fasting: fastingPtr, Sort: sort}

	etag := app.dishes.ETag()
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Header().Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	// Cursor pagination mode (?after=...)
	if qs.Has("after") {
		after := readString(qs, "after", "")
		dishes, nextCursor, err := app.dishes.CursorPage(q, after, limit)
		if err != nil {
			app.serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, envelope{
			"data": dishes,
			"meta": map[string]any{
				"limit":       limit,
				"next_cursor": nextCursor,
				"sort":        sort,
				"filters":     filters,
			},
		})
		return
	}

	// Default offset pagination mode (?page=...&limit=...)
	page, err := readInt(qs, "page", 1)
	if err != nil || page < 1 {
		app.badRequest(w, "page must be a positive number")
		return
	}

	dishes, total, err := app.dishes.Page(q, page, limit)
	if err != nil {
		app.serverError(w, err)
		return
	}

	pages := 0
	if total > 0 {
		pages = int(math.Ceil(float64(total) / float64(limit)))
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": dishes,
		"meta": map[string]any{
			"page":    page,
			"limit":   limit,
			"total":   total,
			"pages":   pages,
			"sort":    sort,
			"filters": filters,
		},
	})
}

func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "dish not found")
		return
	}

	dish, err := app.dishes.ByID(id)
	switch {
	case errors.Is(err, menu.ErrNotFound):
		app.notFound(w, "dish not found")
	case err != nil:
		app.serverError(w, err)
	default:
		b, _ := json.Marshal(dish)
		sum := sha256.Sum256(b)
		etag := fmt.Sprintf(`"%x"`, sum[:8])

		w.Header().Set("Cache-Control", "public, max-age=60")
		w.Header().Set("ETag", etag)
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}

		writeJSON(w, http.StatusOK, envelope{"data": dish})
	}
}