package stream

import (
	"sync"
	"sync/atomic"
)

type Client struct {
	UserID string
	Send   chan []byte
	Done   chan struct{}
	once   sync.Once
}

func NewClient(userID string, bufSize int) *Client {
	if bufSize <= 0 {
		bufSize = 16
	}
	return &Client{
		UserID: userID,
		Send:   make(chan []byte, bufSize),
		Done:   make(chan struct{}),
	}
}

func (c *Client) CloseDone() {
	c.once.Do(func() {
		close(c.Done)
	})
}

type Hub struct {
	mu      sync.RWMutex
	clients map[*Client]struct{}
	byUser  map[string]map[*Client]struct{}
	dropped atomic.Int64
	sent    atomic.Int64
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*Client]struct{}),
		byUser:  make(map[string]map[*Client]struct{}),
	}
}

func (h *Hub) Add(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c] = struct{}{}
	if h.byUser[c.UserID] == nil {
		h.byUser[c.UserID] = make(map[*Client]struct{})
	}
	h.byUser[c.UserID][c] = struct{}{}
}

func (h *Hub) Remove(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		if userSet, ok := h.byUser[c.UserID]; ok {
			delete(userSet, c)
			if len(userSet) == 0 {
				delete(h.byUser, c.UserID)
			}
		}
	}
	c.CloseDone()
}

// ToUser copies matching targets, releases the lock, and sends non-blockingly.
// Slow clients whose send buffer is full are dropped immediately.
func (h *Hub) ToUser(userID string, msg []byte) {
	h.mu.RLock()
	targets := make([]*Client, 0, len(h.byUser[userID]))
	for c := range h.byUser[userID] {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	for _, c := range targets {
		select {
		case c.Send <- msg:
			h.sent.Add(1)
		default:
			h.dropped.Add(1)
			h.Remove(c)
		}
	}
}

func (h *Hub) OpenCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

func (h *Hub) DroppedCount() int64 {
	return h.dropped.Load()
}

func (h *Hub) SentCount() int64 {
	return h.sent.Load()
}
