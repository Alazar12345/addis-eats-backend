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

// health godoc
// @Summary      Health check
// @Description  Returns service health status.
// @Tags         system
// @Produce      json
// @Success      200  {object}  HealthResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /health [get]
func (app *application) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, envelope{"data": map[string]string{"status": "ok"}})
}

// listDishes godoc
// @Summary      List dishes
// @Description  Returns a paginated list of dishes, optionally filtered by fasting status and sorted by name or price. Supports offset pagination (page/limit) or cursor pagination (after/limit).
// @Tags         dishes
// @Produce      json
// @Param        fasting  query     bool    false  "Filter by fasting suitability"
// @Param        sort     query     string  false  "Sort order (name, price, -price)"  Enums(name, price, -price)  default(name)
// @Param        page     query     int     false  "Page number (offset mode, min 1)"  default(1)
// @Param        limit    query     int     false  "Page size (min 1, max 100)"        default(20)
// @Param        after    query     string  false  "Dish ID cursor (cursor mode)"
// @Success      200      {object}  DishListResponse
// @Success      304      {string}  string  "Not Modified (ETag match)"
// @Failure      400      {object}  ErrorResponse
// @Failure      422      {object}  ErrorResponse
// @Failure      500      {object}  ErrorResponse
// @Router       /v1/dishes [get]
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
			app.handleError(w, r, err)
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
		app.handleError(w, r, err)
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

// showDish godoc
// @Summary      Get a dish by ID
// @Description  Returns a single dish by its identifier with ETag caching headers.
// @Tags         dishes
// @Produce      json
// @Param        id   path      string  true  "Dish ID"
// @Success      200  {object}  DishResponse
// @Success      304  {string}  string  "Not Modified (ETag match)"
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /v1/dishes/{id} [get]
func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "dish not found")
		return
	}

	dish, err := app.dishes.ByID(id)
	if err != nil {
		app.handleError(w, r, err)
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
