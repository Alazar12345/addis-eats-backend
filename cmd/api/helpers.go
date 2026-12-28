package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
)

var errInvalidID = errors.New("invalid id")

type envelope map[string]any

// writeJSON handles header ordering: 1. Header, 2. WriteHeader, 3. Write
func writeJSON(w http.ResponseWriter, status int, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":{"message":"internal server error"}}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(b)
}

// writeError outputs the standardized {"error":{"message":"..."}} envelope
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, envelope{
		"error": map[string]string{
			"message": msg,
		},
	})
}

func readID(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if id == "" || len(id) > 32 {
		return "", errInvalidID
	}
	for _, c := range id {
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if !isAlpha && !isDigit && c != '-' {
			return "", errInvalidID
		}
	}
	return id, nil
}

func readString(qs url.Values, key, def string) string {
	if v := qs.Get(key); v != "" {
		return v
	}
	return def
}

func readBool(qs url.Values, key string) (bool, bool) {
	v := qs.Get(key)
	if v == "" {
		return false, false
	}
	b, err := strconv.ParseBool(v)
	return b, err == nil
}

func readSort(qs url.Values, key, def string, allowed []string) (string, bool) {
	sort := readString(qs, key, def)
	return sort, slices.Contains(allowed, sort)
}

func readInt(qs url.Values, key string, def int) (int, error) {
	v := qs.Get(key)
	if v == "" {
		return def, nil
	}
	return strconv.Atoi(v)
}
