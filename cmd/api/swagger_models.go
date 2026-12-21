package main

import (
	"github.com/Alazar12345/addis-eats-backend/internal/menu"
	"github.com/Alazar12345/addis-eats-backend/internal/order"
)

type ErrorDetail struct {
	Message string            `json:"message" example:"the request was not valid"`
	Fields  map[string]string `json:"fields,omitempty"`
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type HealthData struct {
	Status string `json:"status" example:"ok"`
}

type HealthResponse struct {
	Data HealthData `json:"data"`
}

type DishResponse struct {
	Data menu.Dish `json:"data"`
}

type DishListResponse struct {
	Data []menu.Dish    `json:"data"`
	Meta map[string]any `json:"meta"`
}

type OrderResponse struct {
	Data order.Order `json:"data"`
}

type OrderListResponse struct {
	Data []order.Order  `json:"data"`
	Meta map[string]any `json:"meta"`
}

// Courier spec models (Day 57 design / Homework #3)
type CourierModel struct {
	ID          string `json:"id" example:"c1"`
	Name        string `json:"name" example:"Dawit T."`
	Phone       string `json:"phone" example:"0911223344"`
	VehicleType string `json:"vehicle_type" example:"motorbike"`
	Area        string `json:"area" example:"Bole"`
	Status      string `json:"status" example:"available"`
}

type CreateCourierRequest struct {
	Name        string `json:"name" example:"Dawit T."`
	Phone       string `json:"phone" example:"0911223344"`
	VehicleType string `json:"vehicle_type" example:"motorbike"`
	Area        string `json:"area" example:"Bole"`
}

type UpdateCourierRequest struct {
	Status *string `json:"status,omitempty" example:"available"`
	Area   *string `json:"area,omitempty" example:"Kazanchis"`
}

type CourierResponse struct {
	Data CourierModel `json:"data"`
}

type CourierListResponse struct {
	Data []CourierModel `json:"data"`
	Meta map[string]any `json:"meta"`
}
