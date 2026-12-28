package stream

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

var ErrInvalidTicket = errors.New("invalid or expired stream ticket")

type ticketEntry struct {
	userID    string
	expiresAt time.Time
}

type TicketStore struct {
	mu      sync.Mutex
	tickets map[string]ticketEntry
	ttl     time.Duration
}

func NewTicketStore(ttl time.Duration) *TicketStore {
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	return &TicketStore{
		tickets: make(map[string]ticketEntry),
		ttl:     ttl,
	}
}

func (s *TicketStore) Issue(userID string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := "st_" + hex.EncodeToString(b)

	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for k, v := range s.tickets {
		if now.After(v.expiresAt) {
			delete(s.tickets, k)
		}
	}
	s.tickets[token] = ticketEntry{
		userID:    userID,
		expiresAt: now.Add(s.ttl),
	}
	return token, nil
}

// Consume validates and deletes the ticket so it can only be used once.
func (s *TicketStore) Consume(token string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.tickets[token]
	if !ok {
		return "", ErrInvalidTicket
	}
	delete(s.tickets, token)
	if time.Now().After(entry.expiresAt) {
		return "", ErrInvalidTicket
	}
	return entry.userID, nil
}
