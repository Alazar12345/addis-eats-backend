package order

import (
	"fmt"
	"sync"
	"time"
)

type OrderStore interface {
	Create(order Order) (Order, error)
	All() ([]Order, error)
}

type memoryOrderStore struct {
	mu     sync.RWMutex
	orders []Order
}

func NewMemoryStore() *memoryOrderStore {
	return &memoryOrderStore{
		orders: []Order{},
	}
}

func (s *memoryOrderStore) Create(order Order) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	order.ID = fmt.Sprintf("%d", len(s.orders)+1)
	order.CreatedAt = time.Now()
	order.Status = "PLACED"

	s.orders = append(s.orders, order)

	return order, nil
}

func (s *memoryOrderStore) All() ([]Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orders := make([]Order, len(s.orders))
	copy(orders, s.orders)

	return orders, nil
}
