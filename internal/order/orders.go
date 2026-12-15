package order

import (
	"errors"
	"time"

	"github.com/Alazar12345/addis-eats-backend/internal/validator"
)

var (
	ErrNotFound          = errors.New("order not found")
	ErrDishNotFound      = errors.New("dish not found")
	ErrEmptyDishes       = errors.New("items must not be empty")
	ErrInvalidTransition = errors.New("invalid status transition")
)

var ServedAreas = []string{
	"Bole",
	"Kazanchis",
	"Piazza",
	"CMC",
	"Sarbet",
	"Megenagna",
}

func ValidArea(area string) bool {
	for _, a := range ServedAreas {
		if a == area {
			return true
		}
	}
	return false
}

type OrderItem struct {
	DishID          string `json:"dish_id"`
	Name            string `json:"name"`
	PriceSantim     int    `json:"price_santim"`
	Quantity        int    `json:"quantity"`
	LineTotalSantim int    `json:"line_total_santim"`
}

type Order struct {
	ID           string      `json:"id"`
	Phone        string      `json:"phone"`
	Items        []OrderItem `json:"items"`
	TotalSantim  int         `json:"total_santim"`
	PlacedAt     time.Time   `json:"placed_at"`
	DeliveryArea string      `json:"delivery_area"`
	Status       Status      `json:"status"`
}

type Query struct {
	Status *Status
	Area   string
}

// NewOrder constructs a valid Order and enforces domain invariants.
func NewOrder(id, phone, area string, items []OrderItem) (Order, error) {
	if len(items) == 0 {
		return Order{}, &validator.Error{Fields: map[string]string{
			"items": "must not be empty",
		}}
	}

	total := 0
	for _, item := range items {
		total += item.LineTotalSantim
	}

	if total <= 0 {
		return Order{}, errors.New("order total must be positive")
	}

	loc := time.FixedZone("EAT", 3*60*60)
	return Order{
		ID:           id,
		Phone:        phone,
		Items:        items,
		TotalSantim:  total,
		PlacedAt:     time.Now().In(loc),
		DeliveryArea: area,
		Status:       Placed,
	}, nil
}