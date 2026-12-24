package main

import (
	"errors"
	"io"
	"net/http"

	"github.com/Alazar12345/addis-eats-backend/internal/storage"
	"github.com/Alazar12345/addis-eats-backend/internal/upload"
)

func (app *application) uploadDishImage(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	id := r.PathValue("id")
	d, err := app.dishes.ByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "dish not found")
		return
	}
	if !app.canModifyDish(claims, d) {
		writeError(w, http.StatusNotFound, "dish not found")
		return
	}

	// Cap request size before buffering, then bound memory and always remove temp files.
	r.Body = http.MaxBytesReader(w, r.Body, upload.MaxUploadBytes)
	if err := r.ParseMultipartForm(upload.MaxMemoryBytes); err != nil {
		writeError(w, http.StatusBadRequest, "invalid or oversized upload")
		return
	}
	defer r.MultipartForm.RemoveAll()

	file, _, err := r.FormFile("image")
	if err != nil {
		writeError(w, http.StatusBadRequest, "image field is required")
		return
	}
	defer file.Close()

	res, err := upload.ValidateAndGenerateKey(file)
	if err != nil {
		if errors.Is(err, upload.ErrUnsupportedType) || errors.Is(err, upload.ErrImageDimensions) {
			writeJSON(w, http.StatusUnprocessableEntity, envelope{
				"error": map[string]any{
					"message": "validation failed",
					"fields":  map[string]string{"image": err.Error()},
				},
			})
			return
		}
		writeError(w, http.StatusInternalServerError, "could not validate upload")
		return
	}

	// 1. Write the file first (prefer an orphan over a broken DB reference).
	if err := app.files.Save(r.Context(), res.Key, file); err != nil {
		loggerFrom(r).Error("failed to save dish image", "error", err, "dish_id", d.ID)
		writeError(w, http.StatusInternalServerError, "could not save image")
		return
	}

	oldKey := d.ImageKey
	d.ImageKey = res.Key
	d.ImageType = res.ContentType
	d.ImageURL = "/v1/dishes/" + d.ID + "/image"

	// 2. Update the dish record; clean up the new file if this fails.
	if err := app.dishes.SetImage(d.ID, d.ImageKey, d.ImageType); err != nil {
		_ = app.files.Delete(r.Context(), res.Key)
		writeError(w, http.StatusInternalServerError, "could not update dish image")
		return
	}

	// 3. Only now remove the previous image (best-effort).
	if oldKey != "" && oldKey != res.Key {
		_ = app.files.Delete(r.Context(), oldKey)
	}

	loggerFrom(r).Info("dish image uploaded", "dish_id", d.ID, "image_key", res.Key, "content_type", res.ContentType)
	writeJSON(w, http.StatusOK, envelope{"data": d})
}

func (app *application) showDishImage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	d, err := app.dishes.ByID(id)
	if err != nil || d.ImageKey == "" {
		writeError(w, http.StatusNotFound, "image not found")
		return
	}

	f, err := app.files.Open(r.Context(), d.ImageKey)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			writeError(w, http.StatusNotFound, "image not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not open image")
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", d.ImageType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = io.Copy(w, f)
}
