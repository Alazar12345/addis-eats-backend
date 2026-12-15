package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"net/http"

	"github.com/Alazar12345/addis-eats-backend/internal/menu"
	"github.com/Alazar12345/addis-eats-backend/internal/validator"
)

func (app *application) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, envelope{"data": map[string]string{"status": "ok"}})
}

func (app *application) listDishes(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	v := validator.New()

	var fastingPtr *bool
	filters := map[string]any{}

	if qs.Has("fasting") {
		fasting, ok := readBool(qs, "fasting")
		v.Check(ok, "fasting", "must be true or false")
		if ok {
			fastingPtr = &fasting
			filters["fasting"] = fasting
		}
	}

	sort := readString(qs, "sort", "name")
	v.Check(menu.ValidSort(sort), "sort", "must be one of name, price, or -price")

	limit, err := readInt(qs, "limit", 20)
	if err != nil {
		app.badRequest(w, "limit must be an integer")
		return
	}
	v.Check(limit >= 1, "limit", "must be at least 1")

	isCursor := qs.Has("after")
	var page int
	if !isCursor {
		page, err = readInt(qs, "page", 1)
		if err != nil {
			app.badRequest(w, "page must be an integer")
			return
		}
		v.Check(page >= 1, "page", "must be at least 1")
	}

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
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
	if isCursor {
		after := readString(qs, "after", "")
		dishes, nextCursor, err := app.dishes.CursorPage(q, after, limit)
		if err != nil {
			app.handleError(w, err)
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
	dishes, total, err := app.dishes.Page(q, page, limit)
	if err != nil {
		app.handleError(w, err)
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
	if err != nil {
		app.handleError(w, err)
		return
	}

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