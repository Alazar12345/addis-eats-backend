package order

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/Alazar12345/addis-eats-backend/internal/menu"
)

type DishLookup interface {
	ByID(id string) (menu.Dish, error)
}

type OrderStore interface {
	Create(req CreateOrderRequest, dishes DishLookup) (Order, error)
	ByID(id string) (Order, error)
	Filter(q Query) ([]Order, error)
	UpdateStatus(id string, next Status) (Order, error)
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

func (s *memoryOrderStore) Create(req CreateOrderRequest, dishes DishLookup) (Order, error) {
	if len(req.DishIDs) == 0 {
		return Order{}, ErrEmptyDishes
	}

	items := make([]OrderItem, 0, len(req.DishIDs))
	total := 0

	for _, id := range req.DishIDs {
		dish, err := dishes.ByID(id)
		if err != nil {
			if errors.Is(err, menu.ErrNotFound) {
				return Order{}, ErrDishNotFound
			}
			return Order{}, err
		}

		item := OrderItem{
			DishID:      dish.ID,
			Name:        dish.Name,
			PriceSantim: dish.PriceSantim,
			Quantity:    1,
			LineTotal:   dish.PriceSantim,
		}
		items = append(items, item)
		total += item.LineTotal
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	o := Order{
		ID:           fmt.Sprintf("%d", len(s.orders)+1),
		Phone:        req.Phone,
		Items:        items,
		TotalSantim:  total,
		PlacedAt:     time.Now(),
		DeliveryArea: req.DeliveryArea,
		Status:       Placed,
	}

	s.orders = append(s.orders, o)
	return o, nil
}

func (s *memoryOrderStore) ByID(id string) (Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, o := range s.orders {
		if o.ID == id {
			return o, nil
		}
	}
	return Order{}, ErrNotFound
}

func (s *memoryOrderStore) Filter(q Query) ([]Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Order, 0)
	for _, o := range s.orders {
		if q.Status != nil && o.Status != *q.Status {
			continue
		}
		if q.Area != "" && o.DeliveryArea != q.Area {
			continue
		}
		result = append(result, o)
	}
	return result, nil
}
func (s *memoryOrderStore) UpdateStatus(id string, next Status) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, o := range s.orders {
		if o.ID == id {
			if !o.Status.CanTransitionTo(next) {
				return Order{}, ErrInvalidTransition
			}
			s.orders[i].Status = next
			return s.orders[i], nil
		}
	}
	return Order{}, ErrNotFound
}