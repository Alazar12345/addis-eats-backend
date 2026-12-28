package order

import (
	"fmt"
	"strings"

	"github.com/Alazar12345/addis-eats-backend/internal/validator"
)

type OrderItemRequest struct {
	DishID   string `json:"dish_id"`
	Quantity int    `json:"quantity"`
}

type CreateOrderRequest struct {
	Phone        string             `json:"phone"`
	Items        []OrderItemRequest `json:"items"`
	DeliveryArea string             `json:"delivery_area"`
}

func (in *CreateOrderRequest) Normalize() {
	in.Phone = validator.NormalizePhone(in.Phone)
	in.DeliveryArea = strings.TrimSpace(in.DeliveryArea)
	for i := range in.Items {
		in.Items[i].DishID = strings.TrimSpace(in.Items[i].DishID)
	}
}

func (in CreateOrderRequest) Validate(v *validator.Validator) {
	v.Check(in.Phone != "", "phone", "must be provided")
	if in.Phone != "" {
		v.Check(validator.Matches(in.Phone, validator.PhoneRx), "phone", "must be a valid TeleBirr number")
	}

	v.Check(in.DeliveryArea != "", "delivery_area", "must be provided")
	if in.DeliveryArea != "" {
		v.Check(validator.In(in.DeliveryArea, ServedAreas...), "delivery_area", "must be a served delivery area")
	}

	v.Check(len(in.Items) > 0, "items", "must not be empty")
	v.Check(len(in.Items) <= 50, "items", "must not contain more than 50 items")

	dishIDs := make([]string, 0, len(in.Items))
	for i, item := range in.Items {
		v.Check(item.DishID != "", fmt.Sprintf("items[%d].dish_id", i), "must be provided")
		v.Check(item.Quantity >= 1, fmt.Sprintf("items[%d].quantity", i), "must be at least 1")
		v.Check(item.Quantity <= 20, fmt.Sprintf("items[%d].quantity", i), "must not exceed 20")
		if item.DishID != "" {
			dishIDs = append(dishIDs, item.DishID)
		}
	}

	if len(dishIDs) > 1 {
		v.Check(validator.Unique(dishIDs), "items", "must not contain duplicate dish_ids")
	}
}

type UpdateOrderRequest struct {
	Status *string `json:"status"`
}

func (in UpdateOrderRequest) Validate(v *validator.Validator) {
	v.Check(in.Status != nil && strings.TrimSpace(*in.Status) != "", "status", "must be provided")
	if in.Status != nil && strings.TrimSpace(*in.Status) != "" {
		_, ok := ParseStatus(strings.TrimSpace(*in.Status))
		v.Check(ok, "status", "must be a valid order status")
	}
}
