package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/Alazar12345/addis-eats-backend/internal/stream"
)

type statusEvent struct {
	Type      string    `json:"type"`
	OrderID   string    `json:"order_id"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
}

// issueStreamTicket issues a 30-second, single-use ticket for an authenticated user.
// POST /v1/stream/ticket
func (app *application) issueStreamTicket(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFrom(r)
	if !ok {
		app.writeError(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	ticket, err := app.tickets.Issue(claims.Subject)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		"ticket":     ticket,
		"expires_in": 30,
	})
}

// orderStream authenticates via single-use ticket, verifies order ownership,
// then upgrades to WebSocket with origin checking, 32 KB read limit, 30-minute
// lifetime, 30-second ping heartbeat, and one-reader/one-writer goroutines.
// GET /v1/orders/{id}/stream?ticket=...
func (app *application) orderStream(w http.ResponseWriter, r *http.Request) {
	ticket := r.URL.Query().Get("ticket")
	userID, err := app.tickets.Consume(ticket)
	if err != nil {
		app.writeError(w, http.StatusUnauthorized, "invalid or expired stream ticket", nil)
		return
	}

	orderID := r.PathValue("id")
	o, err := app.orders.ByID(orderID)
	if err != nil || o.UserID != userID {
		app.notFound(w, "order not found")
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: app.config.origins,
	})
	if err != nil {
		return
	}
	defer conn.CloseNow()

	conn.SetReadLimit(32 * 1024) // 32 KB max message size

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	client := stream.NewClient(userID, 16)
	app.hub.Add(client)
	defer app.hub.Remove(client)

	app.logger.Info("ws connected", "user_id", userID, "order_id", orderID, "open", app.hub.OpenCount())
	defer app.logger.Info("ws disconnected", "user_id", userID, "order_id", orderID, "open", app.hub.OpenCount())

	// Reader goroutine: consumes incoming frames & control frames (pong).
	go func() {
		defer client.CloseDone()
		for {
			if _, _, err := conn.Read(ctx); err != nil {
				return
			}
		}
	}()

	// Writer loop: single writer serialised through client.Send + 30s heartbeat.
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case msg := <-client.Send:
			wctx, wcancel := context.WithTimeout(ctx, 5*time.Second)
			err := conn.Write(wctx, websocket.MessageText, msg)
			wcancel()
			if err != nil {
				return
			}
		case <-ticker.C:
			pctx, pcancel := context.WithTimeout(ctx, 10*time.Second)
			err := conn.Ping(pctx)
			pcancel()
			if err != nil {
				return
			}
		case <-client.Done:
			return
		case <-ctx.Done():
			_ = conn.Close(websocket.StatusNormalClosure, "session expired")
			return
		}
	}
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
