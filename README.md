# Addis Eats API

A backend API for Addis Eats built with Go.

The project provides menu management and order creation functionality for a food delivery service.

## Features

- Health check endpoint
- View available dishes
- View a single dish by ID
- Create customer orders
- View created orders
- JSON request and response handling
- Input validation
- In-memory data storage

## Technologies

- Go
- net/http standard library
- JSON API
- In-memory storage

## Project Structure


# Addis Eats API

A backend API for Addis Eats built with Go (`net/http`), providing menu browsing, filtering, sorting, and customer order management for a food delivery service in Addis Ababa.

## Project Structure

```text
addis-eats-backend/
├── cmd/
│   └── api/
│       ├── main.go       # Server wiring, logger, and graceful timeouts
│       ├── routes.go     # Resource-grouped ServeMux routing & catch-all 404
│       ├── menu.go       # Health and menu resource handlers
│       ├── orders.go     # Order resource handlers
│       ├── helpers.go    # Envelope writer and typed URL/query helpers
│       └── errors.go     # Standardized JSON error helpers
├── internal/
│   ├── menu/
│   │   ├── menu.go       # Dish model, DishReader interface, Query, ValidSort
│   │   └── memory.go     # Thread-safe in-memory DishReader implementation
│   └── order/
│       ├── orders.go     # Order/OrderItem models, Query, ValidArea, sentinels
│       ├── request.go    # CreateOrderRequest payload struct
│       ├── status.go     # Status enum with String() and MarshalJSON()
│       └── order_store.go# Thread-safe in-memory OrderStore implementation
├── go.mod
├── README.md
└── requests.http
