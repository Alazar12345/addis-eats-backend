package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Alazar12345/addis-eats-backend/internal/ai"
)

type complaintRequest struct {
	OrderID string `json:"order_id"`
	Text    string `json:"text"`
}

type complaintResponse struct {
	OrderID    string  `json:"order_id"`
	Category   string  `json:"category"`
	Confidence float64 `json:"confidence"`
	Inferred   bool    `json:"inferred"`
}

// createComplaint accepts a customer complaint, checks the AI quota, and
// classifies it with a bounded timeout. Any failure or quota exhaustion
// degrades gracefully to "uncategorised" so the complaint is never lost.
// POST /v1/complaints
func (app *application) createComplaint(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFrom(r)
	if !ok {
		app.writeError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	var req complaintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		app.writeError(w, http.StatusBadRequest, "invalid JSON body", nil)
		return
	}
	req.Text = strings.TrimSpace(req.Text)
	if req.Text == "" {
		app.writeError(w, http.StatusBadRequest, "complaint text is required", nil)
		return
	}

	resp := complaintResponse{
		OrderID:  req.OrderID,
		Category: ai.CategoryUncategorised,
		Inferred: false,
	}

	if app.aiQuota.Allow(claims.Subject) {
		start := time.Now()
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		res, err := app.ai.Classify(ctx, req.Text)
		cancel()
		durMs := time.Since(start).Milliseconds()

		if err == nil && res.Valid() {
			resp.Category = res.Category
			resp.Confidence = res.Confidence
			resp.Inferred = true
		} else if err != nil {
			app.logger.Warn("ai classify degraded",
				"task", "classify",
				"prompt_version", ai.ClassifyPromptVersion,
				"duration_ms", durMs,
				"err", err,
			)
		}
		app.logger.Info("ai call",
			"task", "classify",
			"prompt_version", ai.ClassifyPromptVersion,
			"duration_ms", durMs,
			"category", resp.Category,
		)
	} else {
		app.logger.Warn("ai quota exceeded; storing uncategorised", "user_id", claims.Subject)
	}

	writeJSON(w, http.StatusCreated, envelope{"data": resp})
}
