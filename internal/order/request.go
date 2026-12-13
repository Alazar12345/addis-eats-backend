package order

type CreateOrderRequest struct {
	Phone        string   `json:"phone"`
	DishIDs      []string `json:"dish_ids"`
	DeliveryArea string   `json:"delivery_area"`
}
