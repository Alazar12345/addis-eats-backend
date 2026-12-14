package order

import (
	"errors"
	"time"
)

var (
	ErrNotFound     = errors.New("order not found")
	ErrDishNotFound = errors.New("dish not found")
	ErrEmptyDishes  = errors.New("dish_ids must not be empty")
	ErrInvalidTransition = errors.New("invalid status transition")
)

type UpdateOrderRequest struct {
	Status *string `json:"status"`
}

type OrderItem struct {
	DishID      string `json:"dish_id"`
	Name        string `json:"name"`
	PriceSantim int    `json:"price_santim"`
	Quantity    int    `json:"quantity"`
	LineTotal   int    `json:"line_total_santim"`
}

type Order struct {
	ID           string      `json:"id"`
	Phone        string      `json:"phone,omitempty"`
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

func ValidArea(area string) bool {
	switch area {
	case "Bole", "Piassa", "Kazanchis", "Yeka":
		return true
	default:
		return false
	}
}