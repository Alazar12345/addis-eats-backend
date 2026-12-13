package order

import "time"

type OrderItem struct {
	DishID      string `json:"dish_id"`
	Name        string `json:"name"`
	PriceSantim int    `json:"price_santim"`
	Quantity    int    `json:"quantity"`
	LineTotal   int    `json:"line_total_santim"`
}

type Order struct {
	ID           string      `json:"id"`
	Items        []OrderItem `json:"items"`
	TotalSantim  int         `json:"total_santim"`
	CreatedAt    time.Time   `json:"created_at"`
	DishIDs      []string    `json:"dish_ids"`
	DeliveryArea string      `json:"delivery_area"`
	Status       string      `json:"status"`
}
