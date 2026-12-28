package stream

import (
	"errors"
	"testing"
	"time"
)

func TestHubToUserAndDropSlowClient(t *testing.T) {
	h := NewHub()
	fast := NewClient("u-1", 4)
	slow := NewClient("u-1", 1)
	h.Add(fast)
	h.Add(slow)

	// Fill slow client's buffer
	h.ToUser("u-1", []byte(`{"type":"order.status","status":"placed"}`))
	// Next send drops slow client without blocking fast client
	h.ToUser("u-1", []byte(`{"type":"order.status","status":"cooking"}`))

	if h.OpenCount() != 1 {
		t.Fatalf("expected 1 open client after dropping slow client, got %d", h.OpenCount())
	}
	if h.DroppedCount() != 1 {
		t.Fatalf("expected 1 dropped client, got %d", h.DroppedCount())
	}
	if len(fast.Send) != 2 {
		t.Fatalf("expected fast client to receive 2 messages, got %d", len(fast.Send))
	}
	select {
	case <-slow.Done:
	default:
		t.Fatal("expected slow client Done channel to be closed")
	}
}

func TestTicketStoreSingleUseAndExpiry(t *testing.T) {
	store := NewTicketStore(50 * time.Millisecond)
	tok, err := store.Issue("u-42")
	if err != nil {
		t.Fatal(err)
	}

	uid, err := store.Consume(tok)
	if err != nil || uid != "u-42" {
		t.Fatalf("expected u-42, got %q err=%v", uid, err)
	}

	// Reused ticket must be rejected
	if _, err := store.Consume(tok); !errors.Is(err, ErrInvalidTicket) {
		t.Fatalf("expected ErrInvalidTicket on reuse, got %v", err)
	}

	// Expired ticket must be rejected
	tok2, err := store.Issue("u-42")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(60 * time.Millisecond)
	if _, err := store.Consume(tok2); !errors.Is(err, ErrInvalidTicket) {
		t.Fatalf("expected ErrInvalidTicket on expiry, got %v", err)
	}
}
