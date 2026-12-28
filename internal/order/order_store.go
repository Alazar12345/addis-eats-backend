package order

import (
	"errors"
	"fmt"
	"strconv"
	"sync"

	"github.com/Alazar12345/addis-eats-backend/internal/menu"
	"github.com/Alazar12345/addis-eats-backend/internal/validator"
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
	nextID int
	orders []Order
}

func NewMemoryStore() *memoryOrderStore {
	return &memoryOrderStore{
		nextID: 1,
		orders: make([]Order, 0),
	}
}

func (s *memoryOrderStore) Create(req CreateOrderRequest, dishes DishLookup) (Order, error) {
	if len(req.Items) == 0 {
		return Order{}, &validator.Error{Fields: map[string]string{
			"items": "must not be empty",
		}}
	}

	items := make([]OrderItem, 0, len(req.Items))
	missingFields := make(map[string]string)

	for i, reqItem := range req.Items {
		dish, err := dishes.ByID(reqItem.DishID)
		if err != nil {
			if errors.Is(err, menu.ErrNotFound) {
				missingFields[fmt.Sprintf("items[%d].dish_id", i)] = "unknown dish id"
				continue
			}
			return Order{}, err
		}

		items = append(items, OrderItem{
			DishID:          dish.ID,
			Name:            dish.Name,
			PriceSantim:     dish.PriceSantim,
			Quantity:        reqItem.Quantity,
			LineTotalSantim: dish.PriceSantim * reqItem.Quantity,
		})
	}

	if len(missingFields) > 0 {
		return Order{}, &validator.Error{Fields: missingFields}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	id := strconv.Itoa(s.nextID)
	o, err := NewOrder(id, req.Phone, req.DeliveryArea, items)
	if err != nil {
		return Order{}, err
	}

	s.nextID++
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

	result := make([]Order, 0, len(s.orders))
	for _, o := range s.orders {
		if q.UserID != "" && o.UserID != q.UserID {
			continue
		}
		if q.CourierID != "" && o.CourierID != q.CourierID {
			continue
		}
		if q.RestaurantID != "" && o.RestaurantID != q.RestaurantID {
			continue
		}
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
